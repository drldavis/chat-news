# Migration Plan: Next.js to Vite + React Router

> Status: Migration completed. The repository now ships with Vite + React Router (see `frontend/`). This plan is retained for historical context only.

## Overview
This plan outlines migrating from Next.js 15 (with problematic static export) to Vite + React Router for better development experience and predictable routing.

## Current Pain Points with Next.js
- `useSearchParams()` doesn't work with static exports
- Complex workarounds needed for query parameters
- Slower build times
- Over-engineered for our simple SPA needs
- Next.js 15 breaking changes affecting routing

## Target Architecture
- **Build Tool**: Vite
- **Routing**: React Router v6
- **Bundling**: Static SPA (same as current)
- **Hosting**: Same Go backend serving static files

## Migration Steps

### Phase 1: Dependency Changes (30 minutes)

1. **Remove Next.js dependencies**:
   ```bash
   npm uninstall next @types/next
   ```

2. **Add Vite + React Router**:
   ```bash
   npm install vite @vitejs/plugin-react react-router-dom
   npm install -D @types/react-router-dom
   ```

### Phase 2: Configuration (15 minutes)

1. **Create `vite.config.ts`**:
   ```typescript
   import { defineConfig } from 'vite'
   import react from '@vitejs/plugin-react'
   import path from 'path'
   
   export default defineConfig({
     plugins: [react()],
     resolve: {
       alias: {
         '@': path.resolve(__dirname, './src'),
       },
     },
     build: {
       outDir: 'dist',
       assetsDir: 'assets',
     },
     base: '/',
   })
   ```

2. **Update `package.json` scripts**:
   ```json
   {
     "scripts": {
       "dev": "vite",
       "build": "tsc && vite build",
       "preview": "vite preview",
       "lint": "eslint . --ext ts,tsx --report-unused-disable-directives --max-warnings 0"
     }
   }
   ```

3. **Create `index.html` in project root**:
   ```html
   <!doctype html>
   <html lang="en">
     <head>
       <meta charset="UTF-8" />
       <link rel="icon" type="image/svg+xml" href="/favicon.ico" />
       <meta name="viewport" content="width=device-width, initial-scale=1.0" />
       <title>News Chat</title>
     </head>
     <body>
       <div id="root"></div>
       <script type="module" src="/src/main.tsx"></script>
     </body>
   </html>
   ```

### Phase 3: File Structure Changes (45 minutes)

1. **Restructure directories**:
   ```
   frontend/
   ├── src/
   │   ├── main.tsx              # New entry point
   │   ├── App.tsx               # New root component with router
   │   ├── components/           # Keep as-is
   │   ├── hooks/                # Keep as-is
   │   ├── lib/                  # Keep as-is
   │   ├── types/                # Keep as-is
   │   └── pages/                # New: route components
   │       ├── HomePage.tsx      # Converted from app/page.tsx
   │       └── ChatPage.tsx      # Converted from app/chat/page.tsx
   ├── index.html
   ├── vite.config.ts
   └── package.json
   ```

2. **Create `src/main.tsx`**:
   ```typescript
   import React from 'react'
   import ReactDOM from 'react-dom/client'
   import App from './App.tsx'
   import './globals.css'
   
   ReactDOM.createRoot(document.getElementById('root')!).render(
     <React.StrictMode>
       <App />
     </React.StrictMode>,
   )
   ```

3. **Create `src/App.tsx`**:
   ```typescript
   import { BrowserRouter, Routes, Route } from 'react-router-dom'
   import HomePage from './pages/HomePage'
   import ChatPage from './pages/ChatPage'
   
   export default function App() {
     return (
       <BrowserRouter>
         <Routes>
           <Route path="/" element={<HomePage />} />
           <Route path="/chat" element={<ChatPage />} />
         </Routes>
       </BrowserRouter>
     )
   }
   ```

### Phase 4: Convert Route Components (60 minutes)

1. **Convert `app/page.tsx` → `src/pages/HomePage.tsx`**:
   - Remove Next.js specific imports
   - Keep all existing logic
   - Update import paths if needed

2. **Convert `app/chat/page.tsx` → `src/pages/ChatPage.tsx`**:
   - Replace `useSearchParams()` with React Router's `useSearchParams()`
   - Remove Next.js specific imports
   - Keep all authentication and chat logic

   ```typescript
   import { useSearchParams } from 'react-router-dom'
   
   export default function ChatPage() {
     const [searchParams] = useSearchParams()
     const articleId = searchParams.get('articleId')
     
     // Rest of component stays exactly the same
   }
   ```

### Phase 5: Backend Integration (15 minutes)

1. **Update Go backend `main.go`**:
   ```go
   // Change static file serving
   fs := http.FileServer(http.Dir("./frontend/dist/"))
   mux.Handle("/assets/", fs)
   mux.Handle("/favicon.ico", fs)
   
   // SPA fallback (same as before)
   mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
       if r.Method != http.MethodGet {
           http.NotFound(w, r)
           return
       }
       http.ServeFile(w, r, "./frontend/dist/index.html")
   })
   ```

2. **Update deployment workflow**:
   ```yaml
   # In .github/workflows/deploy-dev.yml
   - name: Build frontend
     run: npm run build
     working-directory: ./frontend
   
   # Update cache paths
   - name: Cache frontend build
     uses: actions/cache@v4
     with:
       path: frontend/dist  # Changed from 'out' to 'dist'
   ```

### Phase 6: Testing & Validation (30 minutes)

1. **Local testing**:
   ```bash
   cd frontend
   npm run dev     # Test dev server
   npm run build   # Test production build
   npm run preview # Test production locally
   ```

2. **Integration testing**:
   - Start Go backend
   - Test both routes work with query parameters
   - Verify authentication flow
   - Test WebSocket connections

## Benefits After Migration

### Immediate Benefits
- ✅ **Query parameters work reliably**: No more `useSearchParams()` issues
- ✅ **Faster builds**: Vite is 2-3x faster than Next.js
- ✅ **Simpler configuration**: No framework magic
- ✅ **Better dev server**: Instant HMR, no weird caching issues

### Developer Experience
- ✅ **Predictable behavior**: Standard React patterns
- ✅ **Easier debugging**: Less framework abstractions
- ✅ **Standard tooling**: Works with any React tools/libraries
- ✅ **Future-proof**: Not tied to Next.js breaking changes

### Performance
- ✅ **Smaller bundle**: No Next.js runtime overhead
- ✅ **Faster cold starts**: Vite's optimized dev server
- ✅ **Tree shaking**: Better dead code elimination

## Risks & Mitigations

### Low Risk
- **Route handling**: React Router is well-established and reliable
- **Build output**: Similar to current static export
- **Dependencies**: Using standard, stable libraries

### Mitigation Strategies
- **Test thoroughly locally** before deploying
- **Deploy to dev environment first**
- **Keep Next.js branch** as backup until migration is confirmed working
- **Gradual rollout**: Can deploy behind feature flag if needed

## Estimated Timeline

- **Total effort**: 3-4 hours
- **Downtime**: 0 (deploy to dev first)
- **Rollback time**: 10 minutes (revert deployment)

## File Changes Summary

### Files to Delete
- `next.config.ts`
- `app/` directory (after conversion)
- Next.js dependencies

### Files to Create
- `vite.config.ts`
- `index.html`
- `src/main.tsx`
- `src/App.tsx`
- `src/pages/HomePage.tsx`
- `src/pages/ChatPage.tsx`

### Files to Modify
- `package.json` (scripts and dependencies)
- `main.go` (static file paths)
- `.github/workflows/deploy-dev.yml` (build paths)
- Import statements in existing components (minimal)

## Decision Factors

### Migrate If:
- ✅ Current Next.js issues are blocking development
- ✅ Team prefers simpler, more predictable tooling
- ✅ Build performance is a concern
- ✅ Want standard React patterns without framework constraints

### Stay with Next.js If:
- ❌ Need SSR/SSG features in the future
- ❌ Team has strong Next.js expertise
- ❌ Migration effort isn't worth the benefits
- ❌ Current issues can be solved with acceptable workarounds

## Recommendation

**Strongly recommend migrating to Vite.** The current Next.js static export limitations are causing real development pain, and your application architecture is perfectly suited for a simple SPA approach. The migration effort is low-risk and high-reward.
