'use client';

import React, { useState } from 'react';
import { useTheme, themes, type ThemeName } from '@/contexts/ThemeContext';
import { Button } from '@/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { SwatchIcon, CheckIcon, SunIcon, MoonIcon } from '@heroicons/react/24/outline';
import { cn } from '@/lib/utils';

export function ThemeSwitcher() {
  const { currentTheme, setTheme, isDarkMode, toggleDarkMode } = useTheme();
  const [isOpen, setIsOpen] = useState(false);

  const handleThemeChange = (themeName: ThemeName) => {
    setTheme(themeName);
    setIsOpen(false);
  };

  return (
    <Popover open={isOpen} onOpenChange={setIsOpen}>
      <PopoverTrigger asChild>
        <Button
          variant="outline"
          size="sm"
          className="flex items-center gap-2 h-8"
          aria-label="Change theme"
        >
          <SwatchIcon className="h-4 w-4" />
          <span className="hidden sm:inline">Theme</span>
        </Button>
      </PopoverTrigger>
      <PopoverContent className="w-80 p-3" align="end">
        <div className="space-y-3">
          <div className="flex items-center justify-between">
            <h4 className="font-medium text-sm">Choose a theme</h4>
            <Button
              variant="ghost"
              size="sm"
              onClick={toggleDarkMode}
              className="h-8 w-8 p-0"
              aria-label={isDarkMode ? 'Switch to light mode' : 'Switch to dark mode'}
            >
              {isDarkMode ? (
                <SunIcon className="h-4 w-4" />
              ) : (
                <MoonIcon className="h-4 w-4" />
              )}
            </Button>
          </div>
          <div className="grid grid-cols-1 gap-2">
            {Object.values(themes).map((theme) => (
              <button
                key={theme.name}
                onClick={() => handleThemeChange(theme.name)}
                className={cn(
                  'flex items-center gap-3 p-3 rounded-lg border transition-all duration-200 hover:shadow-sm',
                  currentTheme === theme.name
                    ? 'border-primary bg-primary/5 shadow-sm'
                    : 'border-border hover:border-primary/30'
                )}
              >
                {/* Color Preview */}
                <div className="flex gap-1">
                  <div
                    className="w-4 h-4 rounded-full border border-border"
                    style={{ backgroundColor: theme.colors.primary }}
                  />
                  <div
                    className="w-4 h-4 rounded-full border border-border"
                    style={{ backgroundColor: theme.colors.secondary }}
                  />
                  <div
                    className="w-4 h-4 rounded-full border border-border"
                    style={{ backgroundColor: theme.colors.accent }}
                  />
                </div>
                
                {/* Theme Info */}
                <div className="flex-1 text-left">
                  <div className="font-medium text-sm">{theme.displayName}</div>
                  <div className="text-xs text-muted-foreground">
                    {theme.description}
                  </div>
                </div>
                
                {/* Check Icon */}
                {currentTheme === theme.name && (
                  <CheckIcon className="h-4 w-4 text-primary" />
                )}
              </button>
            ))}
          </div>
          
          {/* Special badge for fun themes */}
          <div className="text-xs text-muted-foreground text-center pt-2 border-t">
            Try <span className="font-medium">Neon Cyberpunk</span> for glow effects or{' '}
            <span className="font-medium">High Contrast</span> for bold shadows!
          </div>
        </div>
      </PopoverContent>
    </Popover>
  );
}