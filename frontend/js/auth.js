async function initAuth() {
    const path = window.location.pathname;
    const authData = await getAuthStatus();
    const authenticated = authData.authenticated;
    
    if (path === '/login') {
        showPage('login');
    } else if (path === '/register') {
        showPage('register');
    } else if (path === '/') {
        if (authenticated) {
            showPage('feed');
        } else {
            window.location.href = '/login';
        }
    }
}

if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initAuth);
} else {
    initAuth();
}

function logout() {
    const form = document.createElement('form');
    form.method = 'POST';
    form.action = '/logout';
    document.body.appendChild(form);
    form.submit();
}