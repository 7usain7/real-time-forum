// auth.js - Authentication handling

async function handleLogin(e) {
    e.preventDefault();
    
    const formData = new FormData(e.target);
    const data = {
        username: formData.get('username'),
        password: formData.get('password')
    };
    
    try {
        const response = await fetch('/login', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(data)
        });
        
        const result = await response.json();
        
        if (result.success) {
            // Store authentication token
            localStorage.setItem('auth_token', result.token);
            // Show feed page
            showPage('feed');
            // Load posts
            loadPosts();
        } else {
            showError('login-error', result.error);
        }
    } catch (error) {
        showError('login-error', 'Network error. Please try again.');
    }
}

async function handleRegister(e) {
    e.preventDefault();
    
    const formData = new FormData(e.target);
    const data = Object.fromEntries(formData.entries());
    
    try {
        const response = await fetch('/register', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(data)
        });
        
        const result = await response.json();
        
        if (result.success) {
            showPage('login');
            showSuccess('Registration successful! Please login.');
        } else {
            showError('register-error', result.error);
        }
    } catch (error) {
        showError('register-error', 'Registration failed. Please try again.');
    }
}

async function logout() {
    try {
        await fetch('/logout', { method: 'POST' });
        
        // Clear local storage and cookies
        localStorage.removeItem('auth_token');
        
        // Redirect to login page
        showPage('login');
    } catch (error) {
        console.error('Logout error:', error);
    }
}

// Helper functions
function showError(elementId, message) {
    const errorEl = document.getElementById(elementId) || createErrorElement(elementId);
    errorEl.textContent = message;
    errorEl.style.display = 'block';
    
    setTimeout(() => {
        errorEl.style.display = 'none';
    }, 5000);
}

function createErrorElement(id) {
    const div = document.createElement('div');
    div.id = id;
    div.className = 'error-message';
    document.querySelector(`#${id.replace('-error', '')}-form`).appendChild(div);
    return div;
}