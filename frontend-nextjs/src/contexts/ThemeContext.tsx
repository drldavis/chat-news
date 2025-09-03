'use client';

import React, { createContext, useContext, useEffect, useState } from 'react';

export type ThemeName = 'light' | 'dark' | 'cyberpunk';

export interface Theme {
  name: ThemeName;
  displayName: string;
  description: string;
  colors: {
    primary: string;
    secondary: string;
    accent: string;
  };
}

export const themes: Record<ThemeName, Theme> = {
  light: {
    name: 'light',
    displayName: 'Light',
    description: 'Clean and minimal',
    colors: {
      primary: '#374151',
      secondary: '#9CA3AF',
      accent: '#3B82F6',
    },
  },
  dark: {
    name: 'dark',
    displayName: 'Dark',
    description: 'Easy on the eyes',
    colors: {
      primary: '#f9fafb',
      secondary: '#9ca3af',
      accent: '#60a5fa',
    },
  },
  cyberpunk: {
    name: 'cyberpunk',
    displayName: 'Cyberpunk',
    description: 'Electric and futuristic',
    colors: {
      primary: '#FF0080',
      secondary: '#00FFFF',
      accent: '#00FF41',
    },
  },
};

interface ThemeContextType {
  currentTheme: ThemeName;
  setTheme: (theme: ThemeName) => void;
  theme: Theme;
}

const ThemeContext = createContext<ThemeContextType | undefined>(undefined);

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const [currentTheme, setCurrentTheme] = useState<ThemeName>('light');

  // Load theme from localStorage and system preference on mount
  useEffect(() => {
    const savedTheme = localStorage.getItem('newsChatTheme') as ThemeName;
    if (savedTheme && themes[savedTheme]) {
      setCurrentTheme(savedTheme);
    } else {
      // If no saved theme, use system preference
      const systemPrefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
      setCurrentTheme(systemPrefersDark ? 'dark' : 'light');
    }
  }, []);

  // Apply theme to document
  useEffect(() => {
    const html = document.documentElement;
    
    // Remove all possible theme classes
    html.classList.remove('dark', 'theme-cyberpunk');
    
    // Apply the current theme
    if (currentTheme === 'dark') {
      html.classList.add('dark');
    } else if (currentTheme === 'cyberpunk') {
      html.classList.add('dark', 'theme-cyberpunk');
    }
    // Light theme uses default :root styles (no class needed)
    
    // Save to localStorage
    localStorage.setItem('newsChatTheme', currentTheme);
  }, [currentTheme]);

  const setTheme = (theme: ThemeName) => {
    setCurrentTheme(theme);
  };

  const value = {
    currentTheme,
    setTheme,
    theme: themes[currentTheme],
  };

  return (
    <ThemeContext.Provider value={value}>
      {children}
    </ThemeContext.Provider>
  );
}

export function useTheme() {
  const context = useContext(ThemeContext);
  if (context === undefined) {
    throw new Error('useTheme must be used within a ThemeProvider');
  }
  return context;
}