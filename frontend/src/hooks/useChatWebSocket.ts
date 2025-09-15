
import { useEffect, useRef, useState, useCallback } from 'react';
import { ChatMessage, WebSocketMessage, WebSocketResponse, ChatConnectionState } from '@/types/api';
import { useAuth } from './useAuth';

interface UseChatWebSocketProps {
  articleId: string;
  userId?: string;
  onMessage?: (message: ChatMessage) => void;
  onHistory?: (messages: ChatMessage[]) => void;
  onError?: (error: string) => void;
}

interface UseChatWebSocketReturn {
  connectionState: ChatConnectionState;
  messages: ChatMessage[];
  sendMessage: (message: string, previousResponseId?: string) => Promise<void>;
  requestHistory: () => Promise<void>;
  connect: () => void;
  disconnect: () => void;
}

const getWebSocketUrl = () => {
  if (import.meta.env.DEV) {
    return 'ws://localhost:8080';
  }
  
  const apiBaseUrl = import.meta.env.VITE_API_BASE_URL;
  if (apiBaseUrl) {
    return apiBaseUrl.replace(/^http/, 'ws');
  }
  
  return 'wss://api.mychatnews.com'; // fallback
};

const WS_URL = getWebSocketUrl();

export function useChatWebSocket({
  articleId,
  userId,
  onMessage,
  onHistory,
  onError
}: UseChatWebSocketProps): UseChatWebSocketReturn {
  const { token, isAuthenticated } = useAuth();
  const wsRef = useRef<WebSocket | null>(null);
  const reconnectTimeoutRef = useRef<NodeJS.Timeout | null>(null);
  const [connectionState, setConnectionState] = useState<ChatConnectionState>('disconnected');
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [reconnectAttempts, setReconnectAttempts] = useState(0);

  const MAX_RECONNECT_ATTEMPTS = 5;
  const RECONNECT_INTERVAL = 3000;

  // Promise-based connection waiting utility
  const waitForOpenConnection = useCallback((socket: WebSocket): Promise<void> => {
    return new Promise((resolve, reject) => {
      console.log('🔍 [DEBUG] waitForOpenConnection called, readyState:', socket.readyState, 'timestamp:', Date.now());
      
      if (socket.readyState === WebSocket.OPEN) {
        console.log('🔍 [DEBUG] WebSocket already open, resolving immediately');
        resolve();
        return;
      }
      
      if (socket.readyState === WebSocket.CLOSED || socket.readyState === WebSocket.CLOSING) {
        console.log('🔍 [DEBUG] WebSocket is closed/closing, rejecting');
        reject(new Error('WebSocket is closed or closing'));
        return;
      }
      
      console.log('🔍 [DEBUG] WebSocket connecting, waiting for open event');
      
      // Add timeout to prevent infinite waiting
      const timeout = setTimeout(() => {
        console.log('🔍 [DEBUG] WebSocket connection timeout after 5s');
        cleanup();
        reject(new Error('WebSocket connection timeout'));
      }, 5000);
      
      const cleanup = () => {
        console.log('🔍 [DEBUG] Cleaning up event listeners');
        clearTimeout(timeout);
        socket.removeEventListener('open', handleOpen);
        socket.removeEventListener('error', handleError);
        socket.removeEventListener('close', handleError);
      };
      
      const handleOpen = () => {
        console.log('🔍 [DEBUG] WebSocket opened, resolving');
        cleanup();
        resolve();
      };
      
      const handleError = (event: Event) => {
        console.log('🔍 [DEBUG] WebSocket error while waiting:', event);
        cleanup();
        reject(new Error('WebSocket connection failed'));
      };
      
      socket.addEventListener('open', handleOpen);
      socket.addEventListener('error', handleError);
      socket.addEventListener('close', handleError);
    });
  }, []);

  const connect = useCallback(() => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      return;
    }

    // Check if user is authenticated
    if (!isAuthenticated || !token) {
      console.warn('Cannot connect to chat - user not authenticated');
      setConnectionState('error');
      onError?.('Authentication required for chat');
      return;
    }

    setConnectionState('connecting');

    try {
      const ws = new WebSocket(`${WS_URL}/api/ws/chat/${articleId}`);
      wsRef.current = ws;

      ws.onopen = () => {
        console.log('WebSocket connected, sending authentication');
        setConnectionState('connecting'); // Still connecting until we get server confirmation
        setReconnectAttempts(0);

        // Send authentication message first
        const authMessage: WebSocketMessage = {
          type: 'auth',
          token: token
        };
        ws.send(JSON.stringify(authMessage));
      };

      ws.onmessage = (event) => {
        try {
          const data: WebSocketResponse = JSON.parse(event.data);
          
          switch (data.type) {
            case 'auth_success':
              console.log('WebSocket authentication successful:', data);
              // Still connecting until we get the connected message
              break;
              
            case 'connected':
              console.log('Chat session connected:', data);
              setConnectionState('connected'); // Now we're truly connected
              
              // Send join message after authentication is complete
              const joinMessage: WebSocketMessage = {
                type: 'join',
                user_id: userId
              };
              ws.send(JSON.stringify(joinMessage));
              break;
              
            case 'response':
              if (data.message) {
                const assistantMessage: ChatMessage = {
                  id: data.message_id || `response_${Date.now()}`,
                  user_id: '',
                  article_id: articleId,
                  role: 'assistant',
                  content: data.message,
                  created_at: new Date().toISOString()
                };
                setMessages(prev => [...prev, assistantMessage]);
                onMessage?.(assistantMessage);
              }
              break;
              
            case 'history':
              if (data.history) {
                setMessages(data.history);
                onHistory?.(data.history);
              } else {
                // Empty history is still valid - notify that history loading is complete
                setMessages([]);
                onHistory?.([]);
              }
              break;
              
            case 'error':
              console.error('WebSocket error:', data.message);
              const errorMsg = data.message || 'Unknown error occurred';
              setConnectionState('error');
              onError?.(errorMsg);
              break;
              
            default:
              console.log('Unknown message type:', data);
          }
        } catch (error) {
          console.error('Failed to parse WebSocket message:', error);
        }
      };

      ws.onerror = (error) => {
        // Only log errors if we're not in the middle of a React Strict Mode cleanup
        if (ws.readyState !== WebSocket.CLOSED) {
          console.error('WebSocket error event:', error);
          console.error('WebSocket readyState:', ws.readyState);
          console.error('WebSocket URL:', ws.url);
          console.error('Current userId:', userId);
          setConnectionState('error');
        }
      };

      ws.onclose = (event) => {
        // Only log unexpected closures (not React Strict Mode cleanup)
        if (event.code !== 1006 || event.reason) {
          console.log('WebSocket closed - Code:', event.code, 'Reason:', event.reason);
        }
        wsRef.current = null;
        
        if (event.code !== 1000 && reconnectAttempts < MAX_RECONNECT_ATTEMPTS) {
          setConnectionState('connecting');
          reconnectTimeoutRef.current = setTimeout(() => {
            setReconnectAttempts(prev => prev + 1);
            connect();
          }, RECONNECT_INTERVAL);
        } else {
          setConnectionState('disconnected');
        }
      };

    } catch (error) {
      console.error('Failed to create WebSocket:', error);
      setConnectionState('error');
    }
  }, [articleId, userId, token, isAuthenticated, reconnectAttempts, onMessage, onHistory, onError]);

  const disconnect = useCallback(() => {
    if (reconnectTimeoutRef.current) {
      clearTimeout(reconnectTimeoutRef.current);
      reconnectTimeoutRef.current = null;
    }
    
    if (wsRef.current) {
      // Only close if not already closing/closed
      if (wsRef.current.readyState === WebSocket.OPEN || wsRef.current.readyState === WebSocket.CONNECTING) {
        wsRef.current.close(1000, 'User disconnected');
      }
      wsRef.current = null;
    }
    
    setConnectionState('disconnected');
    setReconnectAttempts(0);
  }, []);

  const sendMessage = useCallback(async (message: string, previousResponseId?: string) => {
    if (!wsRef.current) {
      console.warn('WebSocket not available');
      return;
    }

    // Add user message to local state immediately for optimistic UI
    const userMessage: ChatMessage = {
      id: `user_${Date.now()}`,
      user_id: userId || '',
      article_id: articleId,
      role: 'user',
      content: message,
      created_at: new Date().toISOString()
    };
    setMessages(prev => [...prev, userMessage]);

    try {
      await waitForOpenConnection(wsRef.current);
      
      // Send message through WebSocket
      const wsMessage: WebSocketMessage = {
        type: 'question',
        message,
        previous_response_id: previousResponseId
      };
      
      wsRef.current.send(JSON.stringify(wsMessage));
    } catch (error) {
      console.error('Failed to send message - WebSocket not ready:', error);
      // TODO: Could implement retry logic or show error to user
    }
  }, [articleId, userId, waitForOpenConnection]);

  const requestHistory = useCallback(async () => {
    console.log('🔍 [DEBUG] requestHistory called, timestamp:', Date.now());
    
    if (!wsRef.current) {
      console.warn('🔍 [DEBUG] WebSocket not available for history request');
      return;
    }

    try {
      console.log('🔍 [DEBUG] Calling waitForOpenConnection before history request');
      await waitForOpenConnection(wsRef.current);
      
      console.log('🔍 [DEBUG] Sending history request');
      const historyMessage: WebSocketMessage = {
        type: 'get_history'
      };
      
      wsRef.current.send(JSON.stringify(historyMessage));
      console.log('🔍 [DEBUG] History request sent successfully');
    } catch (error) {
      console.error('🔍 [DEBUG] Failed to request history - WebSocket not ready:', error);
    }
  }, [waitForOpenConnection]);

  // Auto-connect when articleId changes
  useEffect(() => {
    if (articleId) {
      connect();
    }

    return () => {
      disconnect();
    };
  }, [articleId, connect, disconnect]);

  // Cleanup on unmount
  useEffect(() => {
    return () => {
      disconnect();
    };
  }, [disconnect]);

  return {
    connectionState,
    messages,
    sendMessage,
    requestHistory,
    connect,
    disconnect
  };
}