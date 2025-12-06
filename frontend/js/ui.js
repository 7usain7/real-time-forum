function showPage(pageName) {
    const pages = document.querySelectorAll('.page');
    pages.forEach(page => page.style.display = 'none');
    
    const targetPage = document.getElementById(`${pageName}-page`);
    if (targetPage) {
        targetPage.style.display = 'block';
    }

    const header = document.getElementById('main-header');
    if (pageName === 'login' || pageName === 'register') {
        header.style.display = 'none';
    } else {
        header.style.display = 'block';
    }
}

async function isLoggedIn() {
    try {
        const response = await fetch('/api/auth/status', {
            method: 'GET',
            credentials: 'include'
        });
        
        if (response.ok) {
            const data = await response.json();
            return data.authenticated;
        }
        return false;
    } catch (error) {
        console.error('Auth check failed:', error);
        return false;
    }
}

async function initUI() {
    const path = window.location.pathname;
    const authenticated = await isLoggedIn();
    
    if (path === '/login' || path === '/') {
        if (authenticated) {
            showPage('feed');
        } else {
            showPage('login');
        }
    } else if (path === '/register') {
        showPage('register');
    } else {
        showPage('feed');
    }
}

if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initUI);
} else {
    initUI();
}