# NewsChat Frontend

A simple HTML/CSS/JavaScript frontend for the NewsChat application.

## Features

- **Clean Article Feed**: Displays articles with titles, summaries, scores, and metadata
- **Responsive Design**: Works on both desktop and mobile devices
- **Demo Mode**: Enter "demo" as the auth token to see sample data
- **Pagination**: Navigate through multiple pages of articles
- **Loading States**: Visual feedback while fetching data
- **Error Handling**: Graceful error messages and retry functionality
- **Keyboard Shortcuts**: 
  - `Ctrl/Cmd + R`: Refresh feed
  - `Left/Right Arrow Keys`: Navigate pages

## Usage

1. **Start the server**: Run the Go backend server
2. **Open browser**: Navigate to `http://localhost:8080`
3. **Authenticate**: 
   - Enter "demo" for demo mode with sample data
   - Enter a valid JWT token for real data from the API
4. **Browse articles**: Click through the paginated feed
5. **View articles**: Click article titles to open in new tabs

## Demo Mode

When you enter "demo" as the auth token, the frontend will show sample articles without making API calls. This is useful for:
- Testing the UI without backend setup
- Demonstrating the application
- Frontend development

## File Structure

- `index.html` - Main page structure
- `styles.css` - Responsive styling and theme
- `script.js` - Feed fetching and interaction logic
- `README.md` - This documentation

## Future Enhancements

- Firebase Auth integration
- Real-time chat interface for articles
- User preference management
- Article bookmarking
- Dark mode toggle
- Infinite scroll
- Article search and filtering

## Browser Support

Works in all modern browsers that support:
- ES6+ JavaScript
- CSS Flexbox
- Fetch API
- CSS Grid (for future enhancements)