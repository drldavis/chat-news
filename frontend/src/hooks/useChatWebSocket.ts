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
  connecting: boolean;
  isResponding: boolean;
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
  const { token, isAuthenticated, clearAuthState } = useAuth();
  const wsRef = useRef<WebSocket | null>(null);
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [isConnected, setIsConnected] = useState(false);
  const [connecting, setConnecting] = useState(false);
  const [isResponding, setIsResponding] = useState(false);
  const failedAttemptsRef = useRef(0);
  const reconnectTimeoutRef = useRef<NodeJS.Timeout | null>(null);
  const lastUserMessageRef = useRef<{ message: string; timestamp: string } | null>(null);
  const connectFunctionRef = useRef<(() => void) | null>(null);
  const isConnectingRef = useRef(false);
  const hasActiveSessionRef = useRef(false);
  const shouldReconnectRef = useRef(true);
  const baseReconnectDelayMs = 1000;
  const maxReconnectDelayMs = 30000;
  const maxFailedAttempts = 6;

  const resendPendingMessage = useCallback((socket: WebSocket) => {
    const pendingMessage = lastUserMessageRef.current;
    if (!pendingMessage) {
      return;
    }

    socket.send(JSON.stringify({
      type: 'question',
      message: pendingMessage.message
    }));
  }, []);

  const handleHistoryMessages = useCallback((historyMessages: ChatHistoryMessage[] = [], socket: WebSocket) => {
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

    const pendingMessage = lastUserMessageRef.current;
    setIsResponding(Boolean(pendingMessage));
    if (!pendingMessage) {
      return;
    }

    if (uiMessages.length === 0) {
      resendPendingMessage(socket);
      return;
    }

    const lastHistoryMessage = uiMessages[uiMessages.length - 1];
    const pendingTimestamp = new Date(pendingMessage.timestamp).getTime();
    const lastHistoryTimestamp = new Date(lastHistoryMessage.created_at).getTime();

    if (pendingTimestamp > lastHistoryTimestamp) {
      setMessages(prev => [
        ...prev,
        {
          id: `user_${Date.now()}`,
          user_id: userId || '',
          article_id: articleId,
          role: 'user',
          content: pendingMessage.message,
          created_at: pendingMessage.timestamp
        }
      ]);

      setIsResponding(true);
      resendPendingMessage(socket);
    }
  }, [articleId, onHistory, resendPendingMessage, userId]);

  const handleSocketData = useCallback((socket: WebSocket, data: WebSocketResponse) => {
    switch (data.type) {
      case 'auth_success':
        console.log('Authentication successful');
        break;

      case 'connected':
        console.log('Chat session ready, requesting history');
        socket.send(JSON.stringify({ type: 'get_history' }));
        hasActiveSessionRef.current = true;
        failedAttemptsRef.current = 0;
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
          setIsResponding(false);
          onMessage?.(assistantMessage);
          lastUserMessageRef.current = null;
        }
        break;

      case 'history':
        handleHistoryMessages(data.history, socket);
        break;

      case 'error':
        console.error('Server error:', data.message);
        setIsResponding(false);
        if ((data.message || '').includes('INVALID_TOKEN')) {
          // Stop reconnecting and force re-auth when the token is rejected
          shouldReconnectRef.current = false;
          lastUserMessageRef.current = null;
          failedAttemptsRef.current = 0;
          clearAuthState();
          onError?.('Your session has expired. Please sign in again.');
          return;
        }
        onError?.(data.message || 'Unknown error');
        break;
    }
  }, [articleId, clearAuthState, handleHistoryMessages, onMessage, onError, resendPendingMessage]);

  const scheduleReconnect = useCallback((retryConnect: () => void, event?: CloseEvent) => {
    if (!shouldReconnectRef.current) {
      return;
    }

    if (!lastUserMessageRef.current) {
      failedAttemptsRef.current = 0;
      return;
    }

    if (reconnectTimeoutRef.current) {
      clearTimeout(reconnectTimeoutRef.current);
      reconnectTimeoutRef.current = null;
    }

    const nextAttempt = failedAttemptsRef.current + 1;
    failedAttemptsRef.current = nextAttempt;
    const exceededMaxAttempts = nextAttempt > maxFailedAttempts;

    if (exceededMaxAttempts) {
      console.error('Max reconnect attempts reached. Giving up.');
      shouldReconnectRef.current = false;
      lastUserMessageRef.current = null;
      setIsResponding(false);
      onError?.('Unable to connect to chat server. Please try again later.');
      return;
    }

    const delay = Math.min(baseReconnectDelayMs * (2 ** (nextAttempt - 1)), maxReconnectDelayMs);
    reconnectTimeoutRef.current = setTimeout(() => {
      retryConnect();
    }, delay);

    const closeReason = event?.reason || `code ${event?.code ?? 'unknown'}`;
    console.log(`WebSocket closed (${closeReason}). Scheduling reconnect attempt #${nextAttempt} in ${delay}ms.`);
  }, [baseReconnectDelayMs, maxFailedAttempts, maxReconnectDelayMs, onError]);

  // Main connection effect
  useEffect(() => {
    if (!articleId || !isAuthenticated || !token) {
      return;
    }

    shouldReconnectRef.current = true;

    const connect = () => {
      if (wsRef.current || isConnectingRef.current) {
        return; // Already connected
      }

      setConnecting(true);
      isConnectingRef.current = true;
      hasActiveSessionRef.current = false;
      const websocket = new WebSocket(`${WS_URL}/api/ws/chat/${articleId}`);

      websocket.onopen = () => {
        console.log('WebSocket connected, sending authentication');
        setConnecting(false);
        isConnectingRef.current = false;
        websocket.send(JSON.stringify({ type: 'auth', token }));
      };

      websocket.onmessage = (event) => {
        try {
          const data: WebSocketResponse = JSON.parse(event.data);
          handleSocketData(websocket, data);
        } catch (error) {
          console.error('Failed to parse message:', error);
        }
      };

      websocket.onerror = (error) => {
        console.error('WebSocket error:', error);
      };

      websocket.onclose = (event) => {

        isConnectingRef.current = false;
        wsRef.current = null;
        hasActiveSessionRef.current = false;

        setIsConnected(false);
        setConnecting(false);
        setIsResponding(Boolean(lastUserMessageRef.current));

        if (shouldReconnectRef.current) {
          scheduleReconnect(connect, event);
        }
      };

      wsRef.current = websocket;
    };

    // Store connect function for use in sendMessage
    connectFunctionRef.current = connect;

    // Initial connection
    connect();

    return () => {
      shouldReconnectRef.current = false;
      if (reconnectTimeoutRef.current) {
        clearTimeout(reconnectTimeoutRef.current);
        reconnectTimeoutRef.current = null;
      }
      if (wsRef.current) {
        const socket = wsRef.current;
        socket.onopen = null;
        socket.onmessage = null;
        socket.onerror = null;
        socket.onclose = null;

        if (socket.readyState === WebSocket.OPEN || socket.readyState === WebSocket.CLOSING) {
          socket.close();
        } else if (socket.readyState === WebSocket.CONNECTING) {
          socket.addEventListener('open', () => socket.close(), { once: true });
        }

        wsRef.current = null;
      }
      isConnectingRef.current = false;
      connectFunctionRef.current = null;
    };
  }, [articleId, handleSocketData, isAuthenticated, scheduleReconnect, token]);

  const sendMessage = useCallback((message: string) => {
    console.log('SENDING MESSAGE:', message);
    const timestamp = new Date().toISOString();

    // Add user message optimistically
    const userMessage: ChatMessage = {
      id: `user_${Date.now()}`,
      user_id: userId || '',
      article_id: articleId,
      role: 'user',
      content: message,
      created_at: timestamp
    };
    setMessages(prev => [...prev, userMessage]);
    setIsResponding(true);

    // Store the message with timestamp for potential recovery
    lastUserMessageRef.current = { message, timestamp };

    // If not connected, trigger reconnection
    if (!wsRef.current || wsRef.current.readyState !== WebSocket.OPEN) {
      console.log('WebSocket not connected, storing message and reconnecting...');
      connectFunctionRef.current?.();
      return;
    }

    // Send message to server
    wsRef.current.send(JSON.stringify({
      type: 'question',
      message
    }));
  }, [userId, articleId]);

  return {
    messages,
    sendMessage,
    isConnected,
    connecting,
    isResponding
  };
}
