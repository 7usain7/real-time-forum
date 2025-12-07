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

async function getAuthStatus() {
    try {
        const response = await fetch('/api/auth/status', {
            method: 'GET',
            credentials: 'include'
        });
        
        if (response.ok) {
            const data = await response.json();
            return data; // Returns full object with auth status AND errors
        }
        return { authenticated: false, errors: [] };
    } catch (error) {
        console.error('Auth check failed:', error);
        return { authenticated: false, errors: [] };
    }
}

async function initUI() {
    const authData = await getAuthStatus();
    console.log('Auth data:', authData);
    
    if (authData.authenticated) {
        showPage('feed');
        document.getElementById('main-header').style.display = 'block';
    } else {
        // Determine which page to show based on URL
        const path = window.location.pathname;
        if (path === '/register' || path === '/register.html') {
            showPage('register');
            
            // Show errors in register container
            if (authData.errors && authData.errors.length > 0) {
                showErrors(authData.errors, 'register');
            }
        } else {
            showPage('login');
            
            // Show errors in login container
            if (authData.errors && authData.errors.length > 0) {
                showErrors(authData.errors, 'login');
            }
        }
    }
}

function showErrors(errors, formType) {
    if (!isError(errors)) return;
    
    const containerId = formType === 'login' ? 'login-error' : 'register-error';
    const errorContainer = document.getElementById(containerId);
    
    if (!errorContainer) return;
    
    errorContainer.innerHTML = '';
    
    errors.forEach(error => {
        if (error.trim() === '') return;
        const errorElem = document.createElement('div');
        errorElem.textContent = error;
        errorContainer.appendChild(errorElem);
    });
    
    errorContainer.style.display = 'block';
}

function isError(errors) {
    let hasError = false;
    errors.forEach(error => {
        if (error.trim() !== '') {
            hasError = true;
        }
    });
    return hasError;
}

if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initUI);
} else {
    initUI();
}