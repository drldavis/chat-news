# For You - Personalized Feed Feature

## Overview

The "For You" feature will split the main feed into two tabs:
1. **"For You"** - Articles recommended based on user's preference vector and relevance scores (existing `/api/feed` behavior)
2. **"Top Stories"** - Articles ranked by HackerNews score/popularity without personalization

## Core Requirements

### Feed Structure
- **Two-tab navigation**: "For You" and "Top Stories"
- **Default tab**: For You (shows preference setup if no vector exists)
- **Seamless switching**: Instant tab switching with preserved scroll state

### For You Tab Logic
- **With preference vector**: Use existing `/api/feed` endpoint (already does vector similarity ranking)
- **Without preference vector**: Show existing onboarding flow to create preference vector
- **Vector creation**: Use existing topic selection onboarding (per v1.md specs)

### Top Stories Tab
- **New functionality**: Articles ranked by HN score/popularity (no personalization)
- **Implementation**: New `/api/feed/top-stories` endpoint or query parameter

## Technical Implementation

### Frontend Changes

#### 1. Feed Navigation Component
```typescript
interface FeedTabsProps {
  activeTab: 'for-you' | 'top-stories';
  onTabChange: (tab: 'for-you' | 'top-stories') => void;
  hasPreferenceVector: boolean;
}
```

#### 2. Enhanced FeedContainer
- Tab state management
- Conditional rendering based on active tab and preference vector status
- Preserve existing pagination for Top Stories

#### 3. New Components
- **PreferenceSetup**: Modal for creating initial preference vector (adapts existing onboarding flow)
- **ForYouFeed**: Dedicated component for personalized articles
  - If this doesn't look good we will just use the same component as top stories
- **FeedTabs**: Navigation component for tab switching

### Backend Integration

#### API Endpoints
- **GET /api/feed** - Modified behavior: Only return personalized results if user has preference vector, otherwise return HTTP 422 error
- **GET /api/feed/top-stories** - New endpoint for HN score-based ranking (no personalization)
- **Preference vector endpoints** - Use existing onboarding system from v1.md specs

**Error Response Format for Missing Preference Vector:**
```json
HTTP 422 Unprocessable Entity
{
  "error": "PREFERENCE_VECTOR_REQUIRED",
  "message": "User has not completed preference setup",
  "requires_onboarding": true
}
```

#### Vector Embeddings Integration
- **For You tab**: Use modified `/api/feed` endpoint that requires preference vector
- **Top Stories tab**: New endpoint that sorts by HN points/rank instead of vector similarity
- **Onboarding**: Use existing topic selection and preference vector creation system
- **API Behavior Change**: `/api/feed` should return error/empty state when user has no preference vector

**Top Stories Ranking Algorithm:**
```
ranking_score = hn_points * time_decay_factor
where time_decay_factor = e^(-age_in_hours / 24)
```
- Balances popularity (HN points) with freshness (time decay)
- Articles lose ~63% ranking power after 24 hours
- Encourages fresh content while respecting HN scoring

### User Experience Flow

#### New User (No Preference Vector)
1. Lands on "For You" tab by default
2. Sees PreferenceSetup modal overlay with topic selection (adapts v1.md onboarding flow)
3. Completes preference vector creation via modal without leaving feed page
4. Modal closes and shows personalized "For You" feed using existing `/api/feed`
5. Can switch to "Top Stories" for HN-ranked content

**Onboarding Integration Details:**
- **Trigger**: When For You tab detects HTTP 422 error from `/api/feed`
- **Modal Content**: Adapt existing topic selection from v1.md onboarding flow
- **Completion**: Close modal and refetch `/api/feed` to show personalized results
- **Cancellation**: Allow user to cancel and switch to Top Stories tab

#### Existing User (Has Preference Vector)
1. Can freely switch between tabs
2. "For You" shows existing personalized feed (current behavior)
3. "Top Stories" shows HN score-ranked articles (new functionality)

## Implementation Plan

### Phase 1: Backend API Changes
- [ ] Modify `/api/feed` endpoint to require preference vector (return error if empty)
- [ ] Create new `/api/feed/top-stories` backend endpoint
- [ ] Implement HN score-based ranking (no vector similarity)
- [ ] Update error handling for missing preference vectors

### Phase 2: UI Foundation
- [ ] Create FeedTabs navigation component
- [ ] Add tab state to FeedContainer
- [ ] Implement tab switching logic
- [ ] Add useTopStoriesFeed hook
- [ ] Handle preference vector missing state in For You tab

### Phase 3: Polish & Optimization
- [ ] Smooth transitions between tabs
- [ ] Loading states and error handling
- [ ] Performance optimization
- [ ] Tab state persistence

## Technical Details

### Preference Vector Creation
- **Method**: Use existing topic selection onboarding from v1.md (lines 129-144)
- **Storage**: Already implemented in users table with preferences_vector field
- **Updates**: Leverage existing implicit feedback system (lines 145-164 in v1.md)

### Vector Embeddings Integration
- **For You tab**: Use modified `/api/feed` endpoint (requires preference vector, no fallback to top stories)
- **Top Stories tab**: New endpoint that sorts by HN points/rank/num_comments
- **Frontend Handling**: When `/api/feed` returns error for missing preference vector, show onboarding flow

### State Management
- **Tab persistence**: Remember user's last selected tab across sessions using localStorage
  - First visit: Default to "For You" tab
  - Subsequent visits: Load user's last selected tab
  - Fallback: "For You" if localStorage is unavailable
- **Feed caching**: Cache both feeds to avoid re-fetching on tab switches
  - **Cache duration**: 30 minutes for both feeds (articles only update hourly via ingestion)
  - **Rationale**: No benefit to shorter cache since source data refreshes every hour
- **Preference status**: Track whether user has completed preference setup

**Tab Persistence Implementation:**
```typescript
// Default tab selection logic
const getDefaultTab = (): 'for-you' | 'top-stories' => {
  const savedTab = localStorage.getItem('preferred-feed-tab');
  return (savedTab as 'for-you' | 'top-stories') || 'for-you';
};

// Save tab selection
const saveTabPreference = (tab: 'for-you' | 'top-stories') => {
  localStorage.setItem('preferred-feed-tab', tab);
};
```

## Success Criteria

### User Engagement
- Users successfully create preference vectors
- Increased time spent in "For You" vs "Top Stories"
- Higher click-through rates on personalized recommendations

### Technical Performance
- Fast tab switching (< 200ms)
- Efficient vector similarity calculations
- Proper fallback handling for edge cases

## Future Enhancements

### Preference Refinement
- Allow users to edit/update their preference vector
- Learn from user interactions to automatically refine preferences
- Provide feedback mechanisms for recommendation quality

### Advanced Features
- Hybrid ranking combining relevance scores with recency/popularity
- Topic-based filtering within For You feed
- Explanation of why articles were recommended