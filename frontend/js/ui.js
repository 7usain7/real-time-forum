// ui.js - Page navigation and UI management

let currentPage = 'login';

// Initialize the app
function initApp() {
    // Check URL hash for page (e.g., #login, #register, #feed)
    const hash = window.location.hash.substring(1);
    if (hash) {
        showPage(hash);
    } else {
        // Check if user is logged in (you might have a token or cookie check)
        const isLoggedIn = checkIfLoggedIn();
        if (isLoggedIn) {
            showPage('feed');
        } else {
            showPage('login');
        }
    }
    
    // Setup navigation event listeners
    setupEventListeners();
}

// Show a specific page, hide others
function showPage(pageName) {
    // Update URL hash without refreshing
    window.location.hash = pageName;
    
    // Hide all pages
    const pages = document.querySelectorAll('.page');
    pages.forEach(page => {
        page.style.display = 'none';
    });
    
    // Show the requested page
    const targetPage = document.getElementById(`${pageName}-page`);
    if (targetPage) {
        targetPage.style.display = 'block';
    }
    
    // Show/hide header based on authentication
    const header = document.getElementById('main-header');
    const isAuthPage = pageName === 'login' || pageName === 'register';
    
    if (isAuthPage) {
        header.style.display = 'none';
    } else {
        header.style.display = 'block';
    }
    
    // Load page-specific content
    loadPageContent(pageName);
    
    currentPage = pageName;
}

// Load content for specific page
function loadPageContent(pageName) {
    switch(pageName) {
        case 'feed':
            loadPosts();
            break;
        case 'chat':
            loadChatUsers();
            break;
        case 'profile':
            loadUserProfile();
            break;
        // Add more cases as needed
    }
}

// Check if user is logged in (example)
function checkIfLoggedIn() {
    // Check for session cookie or localStorage token
    const token = localStorage.getItem('auth_token');
    const sessionCookie = document.cookie.includes('session_id=');
    return !!token || sessionCookie;
}

// Setup event listeners
function setupEventListeners() {
    // Login form submission
    const loginForm = document.getElementById('login-form');
    if (loginForm) {
        loginForm.addEventListener('submit', handleLogin);
    }
    
    // Register form submission
    const registerForm = document.getElementById('register-form');
    if (registerForm) {
        registerForm.addEventListener('submit', handleRegister);
    }
    
    // Logout button
    const logoutBtn = document.querySelector('[onclick="logout()"]');
    if (logoutBtn) {
        logoutBtn.addEventListener('click', logout);
    }
}

// Handle hash changes (when user uses browser back/forward)
window.addEventListener('hashchange', function() {
    const page = window.location.hash.substring(1);
    if (page) {
        showPage(page);
    }
});

// Initialize when DOM is loaded
document.addEventListener('DOMContentLoaded', initApp);