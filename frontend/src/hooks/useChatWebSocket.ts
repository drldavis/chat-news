import { useEffect, useState, useCallback, useRef } from 'react';
import { ChatMessage, WebSocketResponse, ChatHistoryMessage } from '@/types/api';
import { useAuth } from './useAuth';

interface UseChatWebSocketProps {
  articleId: string;
  userId?: string;
  onMessage?: (message: ChatMessage) => void;
  onHistory?: (messages: ChatMessage[]) => void;
  onError?: (error: string) => void;
}

interface UseChatWebSocketReturn {
  messages: ChatMessage[];
  sendMessage: (message: string) => void;
  isConnected: boolean;
}

const getWebSocketUrl = () => {
  if (import.meta.env.DEV) {
    return 'ws://localhost:8080';
  }
  
  const apiBaseUrl = import.meta.env.VITE_API_BASE_URL;
  return apiBaseUrl.replace(/^http/, 'ws');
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
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [isConnected, setIsConnected] = useState(false);
  const [lastResponseId, setLastResponseId] = useState<string | undefined>();

  useEffect(() => {
    if (!wsRef.current && articleId && isAuthenticated && token) {
      const websocket = new WebSocket(`${WS_URL}/api/ws/chat/${articleId}`);
      
      websocket.onopen = () => {
        console.log('WebSocket connected, sending authentication');
        // Only send auth message first
        websocket.send(JSON.stringify({ type: 'auth', token }));
      };
      
      websocket.onmessage = (event) => {
        try {
          const data: WebSocketResponse = JSON.parse(event.data);
          
          switch (data.type) {
            case 'auth_success':
              console.log('Authentication successful');
              // Don't send join yet, wait for connected
              break;
              
            case 'connected':
              console.log('Chat session ready, sending join and requesting history');
              // Now send join and get history
              websocket.send(JSON.stringify({ type: 'join', user_id: userId }));
              websocket.send(JSON.stringify({ type: 'get_history' }));
              setIsConnected(true);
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
                
                // Store the response ID for conversation context
                if (data.previous_response_id) {
                  setLastResponseId(data.previous_response_id);
                }
              }
              break;
              
            case 'history':
              const historyMessages: ChatHistoryMessage[] = data.history || [];
              // Convert ChatHistoryMessage[] to ChatMessage[] for UI display
              const uiMessages: ChatMessage[] = historyMessages.map(msg => ({
                id: msg.id,
                user_id: msg.role === 'user' ? (userId || '') : '',
                article_id: articleId,
                role: msg.role as 'user' | 'assistant',
                content: msg.content,
                created_at: msg.created_at
              }));
              setMessages(uiMessages);
              onHistory?.(uiMessages);
              break;
              
            case 'error':
              console.error('Server error:', data.message);
              onError?.(data.message || 'Unknown error');
              break;
          }
        } catch (error) {
          console.error('Failed to parse message:', error);
        }
      };
      
      websocket.onerror = (error) => {
        console.error('WebSocket error:', error);
      };
      
      websocket.onclose = () => {
        console.log('WebSocket closed');
        setIsConnected(false);
      };
      
      wsRef.current = websocket;
      
      return () => {
        if (wsRef.current) {
          wsRef.current.close();
          wsRef.current = null;
        }
        setIsConnected(false);
      };
    }
  }, [articleId, isAuthenticated, token, userId, onMessage, onHistory, onError]);

  const sendMessage = useCallback((message: string) => {
    if (!wsRef.current || wsRef.current.readyState !== WebSocket.OPEN) {
      console.warn('WebSocket not connected');
      return;
    }

    // Add user message optimistically
    const userMessage: ChatMessage = {
      id: `user_${Date.now()}`,
      user_id: userId || '',
      article_id: articleId,
      role: 'user',
      content: message,
      created_at: new Date().toISOString()
    };
    setMessages(prev => [...prev, userMessage]);

    // Send to server with conversation context
    wsRef.current.send(JSON.stringify({
      type: 'question',
      message,
      previous_response_id: lastResponseId
    }));
  }, [userId, articleId, lastResponseId]);

  return {
    messages,
    sendMessage,
    isConnected
  };
}