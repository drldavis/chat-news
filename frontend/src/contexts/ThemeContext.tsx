
import React, { useEffect, useState } from 'react';
import { type ThemeName, themes } from './theme-constants';
import { ThemeContext } from './theme-context';

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  // Initialize with a function to avoid race conditions
  const [currentTheme, setCurrentTheme] = useState<ThemeName>(() => {
    // Check if we're in a browser environment
    if (typeof window === 'undefined') return 'cyberpunk';

    const savedTheme = localStorage.getItem('newsChatTheme') as ThemeName;
    if (savedTheme && themes[savedTheme]) {
      return savedTheme;
    }
    // Default to cyberpunk if no saved theme
    return 'cyberpunk';
  });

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

