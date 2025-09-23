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