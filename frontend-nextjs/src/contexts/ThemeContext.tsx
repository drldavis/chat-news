'use client';

import React, { createContext, useContext, useEffect, useState } from 'react';

export type ThemeName = 'neutral' | 'ocean' | 'sunset' | 'forest' | 'cyberpunk' | 'bold';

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
  neutral: {
    name: 'neutral',
    displayName: 'Default',
    description: 'Clean and minimal',
    colors: {
      primary: '#374151',
      secondary: '#9CA3AF',
      accent: '#3B82F6',
    },
  },
  ocean: {
    name: 'ocean',
    displayName: 'Ocean Blue',
    description: 'Professional and trustworthy',
    colors: {
      primary: '#1E40AF',
      secondary: '#3B82F6',
      accent: '#06B6D4',
    },
  },
  sunset: {
    name: 'sunset',
    displayName: 'Sunset',
    description: 'Warm and energetic',
    colors: {
      primary: '#EA580C',
      secondary: '#FB923C',
      accent: '#F59E0B',
    },
  },
  forest: {
    name: 'forest',
    displayName: 'Forest Green',
    description: 'Calm and focused',
    colors: {
      primary: '#166534',
      secondary: '#22C55E',
      accent: '#10B981',
    },
  },
  cyberpunk: {
    name: 'cyberpunk',
    displayName: 'Neon Cyberpunk',
    description: 'Electric and futuristic',
    colors: {
      primary: '#FF0080',
      secondary: '#00FFFF',
      accent: '#00FF41',
    },
  },
  bold: {
    name: 'bold',
    displayName: 'High Contrast',
    description: 'Bold and striking',
    colors: {
      primary: '#000000',
      secondary: '#FFFFFF',
      accent: '#EF4444',
    },
  },
};

interface ThemeContextType {
  currentTheme: ThemeName;
  setTheme: (theme: ThemeName) => void;
  theme: Theme;
  isDarkMode: boolean;
  toggleDarkMode: () => void;
  setDarkMode: (isDark: boolean) => void;
}

const ThemeContext = createContext<ThemeContextType | undefined>(undefined);

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const [currentTheme, setCurrentTheme] = useState<ThemeName>('neutral');
  const [isDarkMode, setIsDarkMode] = useState<boolean>(false);

  // Load theme and dark mode from localStorage and system preference on mount
  useEffect(() => {
    const savedTheme = localStorage.getItem('newsChatTheme') as ThemeName;
    if (savedTheme && themes[savedTheme]) {
      setCurrentTheme(savedTheme);
    }

    // Check for saved dark mode preference, or use system preference
    const savedDarkMode = localStorage.getItem('newsChatDarkMode');
    if (savedDarkMode !== null) {
      setIsDarkMode(savedDarkMode === 'true');
    } else {
      // Use system preference if no saved preference
      const systemPrefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
      setIsDarkMode(systemPrefersDark);
    }
  }, []);

  // Apply theme and dark mode to document
  useEffect(() => {
    const html = document.documentElement;
    
    // Get all theme classes to remove (excluding the current one)
    const themeClassesToRemove = [
      'theme-neutral',
      'theme-ocean', 
      'theme-sunset',
      'theme-forest',
      'theme-cyberpunk',
      'theme-bold'
    ].filter(className => className !== `theme-${currentTheme}`);
    
    // Add current theme class first (if not already present)
    const newThemeClass = `theme-${currentTheme}`;
    if (!html.classList.contains(newThemeClass)) {
      html.classList.add(newThemeClass);
    }
    
    // Then remove other theme classes
    html.classList.remove(...themeClassesToRemove);
    
    // Apply dark mode
    if (isDarkMode) {
      html.classList.add('dark');
    } else {
      html.classList.remove('dark');
    }
    
    // Save to localStorage
    localStorage.setItem('newsChatTheme', currentTheme);
    localStorage.setItem('newsChatDarkMode', isDarkMode.toString());
  }, [currentTheme, isDarkMode]);

  const setTheme = (theme: ThemeName) => {
    setCurrentTheme(theme);
  };

  const toggleDarkMode = () => {
    setIsDarkMode(!isDarkMode);
  };

  const setDarkMode = (isDark: boolean) => {
    setIsDarkMode(isDark);
  };

  const value = {
    currentTheme,
    setTheme,
    theme: themes[currentTheme],
    isDarkMode,
    toggleDarkMode,
    setDarkMode,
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