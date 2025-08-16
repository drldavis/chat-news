// Global state
let currentToken = null;
let currentPage = 1;
let articlesPerPage = 10;
let totalArticles = 0;
let isLoading = false;

// DOM elements
const authSection = document.getElementById('authSection');
const mainContent = document.getElementById('mainContent');
const loading = document.getElementById('loading');
const error = document.getElementById('error');
const errorMessage = document.getElementById('errorMessage');
const articlesContainer = document.getElementById('articlesContainer');
const pagination = document.getElementById('pagination');
const prevButton = document.getElementById('prevButton');
const nextButton = document.getElementById('nextButton');
const pageInfo = document.getElementById('pageInfo');

// Authentication
function authenticate() {
    const token = document.getElementById('authToken').value.trim();
    
    if (!token) {
        alert('Please enter an auth token');
        return;
    }
    
    // For demo purposes, accept any token or 'demo'
    currentToken = token === 'demo' ? 'demo-token' : token;
    
    // Hide auth section and show main content
    authSection.style.display = 'none';
    mainContent.style.display = 'block';
    
    // Load the feed
    loadFeed();
}

// API calls
async function fetchFeed(offset = 0, limit = articlesPerPage) {
    const url = `/feed?limit=${limit}&offset=${offset}`;
    
    const headers = {
        'Content-Type': 'application/json'
    };
    
    // Add authorization header (skip for demo mode and local bypass)
    if (currentToken !== 'demo-token' && currentToken !== 'local-bypass') {
        headers['Authorization'] = `Bearer ${currentToken}`;
    }
    
    try {
        const response = await fetch(url, { headers });
        
        if (!response.ok) {
            throw new Error(`HTTP ${response.status}: ${response.statusText}`);
        }
        
        return await response.json();
    } catch (err) {
        console.error('Feed fetch error:', err);
        throw err;
    }
}

// Feed loading
async function loadFeed(page = 1) {
    if (isLoading) return;
    
    isLoading = true;
    currentPage = page;
    
    showLoading();
    hideError();
    
    try {
        const offset = (page - 1) * articlesPerPage;
        let feedData;
        
        if (currentToken === 'demo-token') {
            // Demo mode - generate fake data
            feedData = generateDemoFeed(offset, articlesPerPage);
        } else {
            // Real API call (works for both authenticated and local bypass)
            feedData = await fetchFeed(offset, articlesPerPage);
        }
        
        totalArticles = feedData.total;
        
        renderArticles(feedData.articles);
        updatePagination();
        
    } catch (err) {
        showError(err.message);
    } finally {
        hideLoading();
        isLoading = false;
    }
}

// Demo data generator
function generateDemoFeed(offset, limit) {
    const demoArticles = [
        {
            id: '1',
            title: 'Show HN: I built a tool that converts any website into a JSON API',
            url: 'https://example.com/website-to-api',
            summary: 'A new service that automatically generates REST APIs from any website by analyzing its structure and content. It handles dynamic content, forms, and even provides webhook capabilities.',
            author: 'apibuilder',
            score: 342,
            published_at: '2025-01-15T10:30:00Z'
        },
        {
            id: '2', 
            title: 'The Hidden Costs of Microservices: A 5-Year Retrospective',
            url: 'https://example.com/microservices-costs',
            summary: 'After 5 years of running microservices in production, we\'ve learned some hard lessons about operational complexity, debugging challenges, and the true cost of distributed systems.',
            author: 'devops_veteran',
            score: 598,
            published_at: '2025-01-15T09:15:00Z'
        },
        {
            id: '3',
            title: 'SQLite is all you need for most applications',
            url: 'https://example.com/sqlite-enough',
            summary: 'A deep dive into why SQLite can handle much more traffic than most people think. Covers performance benchmarks, scaling strategies, and real-world case studies.',
            author: 'db_engineer',
            score: 756,
            published_at: '2025-01-15T08:45:00Z'
        },
        {
            id: '4',
            title: 'Ask HN: What are the best practices for API versioning?',
            url: 'https://example.com/api-versioning',
            summary: 'Community discussion about different approaches to API versioning, including semantic versioning, date-based versions, and backward compatibility strategies.',
            author: 'api_designer',
            score: 123,
            published_at: '2025-01-15T07:20:00Z'
        },
        {
            id: '5',
            title: 'Why I switched from React to Svelte and never looked back',
            url: 'https://example.com/react-to-svelte',
            summary: 'A frontend developer\'s journey from React to Svelte, covering performance improvements, developer experience, and lessons learned during the migration.',
            author: 'frontend_dev',
            score: 445,
            published_at: '2025-01-15T06:00:00Z'
        }
    ];
    
    // Simulate more articles for pagination
    const allArticles = [];
    for (let i = 0; i < 25; i++) {
        demoArticles.forEach((article, index) => {
            allArticles.push({
                ...article,
                id: `${i}-${index}`,
                title: `${article.title} (Page ${Math.floor(i/5) + 1})`,
                score: article.score + Math.floor(Math.random() * 100)
            });
        });
    }
    
    const articles = allArticles.slice(offset, offset + limit);
    
    return {
        articles,
        total: allArticles.length,
        offset,
        limit,
        has_more: offset + limit < allArticles.length
    };
}

// Rendering
function renderArticles(articles) {
    articlesContainer.innerHTML = '';
    
    if (articles.length === 0) {
        articlesContainer.innerHTML = '<p style="text-align: center; color: #64748b; padding: 2rem;">No articles found.</p>';
        return;
    }
    
    articles.forEach(article => {
        const articleElement = createArticleCard(article);
        articlesContainer.appendChild(articleElement);
    });
}

function createArticleCard(article) {
    const card = document.createElement('div');
    card.className = 'article-card';
    
    const publishedDate = new Date(article.published_at);
    const timeAgo = getTimeAgo(publishedDate);
    
    card.innerHTML = `
        <div class="article-header">
            <div>
                <h3 class="article-title">
                    <a href="${article.url}" target="_blank" rel="noopener noreferrer">
                        ${escapeHtml(article.title)}
                    </a>
                </h3>
                <div class="article-meta">
                    <span>by ${escapeHtml(article.author)}</span>
                    <span>${timeAgo}</span>
                    <span class="article-score">${article.score} points</span>
                </div>
            </div>
        </div>
        <div class="article-summary">
            ${escapeHtml(article.summary || 'No summary available.')}
        </div>
        <div class="article-actions">
            <button class="btn btn-primary" onclick="startChat('${article.id}')">
                💬 Chat about this
            </button>
            <button class="btn btn-secondary" onclick="shareArticle('${article.id}')">
                🔗 Share
            </button>
        </div>
    `;
    
    return card;
}

// Pagination
function updatePagination() {
    const totalPages = Math.ceil(totalArticles / articlesPerPage);
    
    if (totalPages <= 1) {
        pagination.style.display = 'none';
        return;
    }
    
    pagination.style.display = 'flex';
    
    prevButton.disabled = currentPage <= 1;
    nextButton.disabled = currentPage >= totalPages;
    
    pageInfo.textContent = `Page ${currentPage} of ${totalPages}`;
}

function previousPage() {
    if (currentPage > 1) {
        loadFeed(currentPage - 1);
    }
}

function nextPage() {
    const totalPages = Math.ceil(totalArticles / articlesPerPage);
    if (currentPage < totalPages) {
        loadFeed(currentPage + 1);
    }
}

// UI state management
function showLoading() {
    loading.style.display = 'block';
    articlesContainer.style.display = 'none';
    pagination.style.display = 'none';
}

function hideLoading() {
    loading.style.display = 'none';
    articlesContainer.style.display = 'block';
}

function showError(message) {
    error.style.display = 'block';
    errorMessage.textContent = message;
    articlesContainer.style.display = 'none';
    pagination.style.display = 'none';
}

function hideError() {
    error.style.display = 'none';
}

// Utility functions
function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

function getTimeAgo(date) {
    const now = new Date();
    const diffMs = now - date;
    const diffHours = Math.floor(diffMs / (1000 * 60 * 60));
    const diffDays = Math.floor(diffHours / 24);
    
    if (diffDays > 0) {
        return `${diffDays} day${diffDays > 1 ? 's' : ''} ago`;
    } else if (diffHours > 0) {
        return `${diffHours} hour${diffHours > 1 ? 's' : ''} ago`;
    } else {
        return 'Less than an hour ago';
    }
}

// Action handlers
function refreshFeed() {
    loadFeed(currentPage);
}

function startChat(articleId) {
    // Placeholder for chat functionality
    alert(`Chat functionality for article ${articleId} will be implemented in the next phase!`);
}

function shareArticle(articleId) {
    // Simple share functionality
    if (navigator.share) {
        navigator.share({
            title: 'Check out this article from NewsChat',
            url: window.location.href
        });
    } else {
        // Fallback - copy URL to clipboard
        navigator.clipboard.writeText(window.location.href).then(() => {
            alert('Link copied to clipboard!');
        });
    }
}

// Keyboard shortcuts
document.addEventListener('keydown', (e) => {
    if (e.ctrlKey || e.metaKey) {
        switch(e.key) {
            case 'r':
                e.preventDefault();
                refreshFeed();
                break;
        }
    }
    
    // Arrow key navigation
    if (e.target.tagName !== 'INPUT') {
        switch(e.key) {
            case 'ArrowLeft':
                if (currentPage > 1) previousPage();
                break;
            case 'ArrowRight':
                const totalPages = Math.ceil(totalArticles / articlesPerPage);
                if (currentPage < totalPages) nextPage();
                break;
        }
    }
});

// Check if we're in local development and try auto-loading
async function tryAutoLoad() {
    try {
        // Try to fetch feed without auth (will work in local development)
        const response = await fetch('/feed?limit=1');
        if (response.ok) {
            // We're in local development mode - auto authenticate
            currentToken = 'local-bypass';
            authSection.style.display = 'none';
            mainContent.style.display = 'block';
            loadFeed();
            return true;
        }
    } catch (err) {
        // Fall back to auth form
        console.log('Auto-load failed, showing auth form');
    }
    return false;
}

// Initialize
document.addEventListener('DOMContentLoaded', async () => {
    // Try auto-loading for local development
    const autoLoaded = await tryAutoLoad();
    
    if (!autoLoaded) {
        // Focus on auth input if auto-load didn't work
        document.getElementById('authToken').focus();
        
        // Allow Enter key to authenticate
        document.getElementById('authToken').addEventListener('keypress', (e) => {
            if (e.key === 'Enter') {
                authenticate();
            }
        });
    }
});