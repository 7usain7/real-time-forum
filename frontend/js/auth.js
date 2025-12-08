async function initAuth() {
    const path = window.location.pathname;
    const authData = await getAuthStatus();
    const authenticated = authData.authenticated;
    
    if (path === '/login') {
        if (authenticated) {
            window.location.href = '/';
            return;
        }
        showPage('login');
    } else if (path === '/register') {
        if (authenticated) {
            window.location.href = '/';
            return;
        }
        setupRegisterForm();
        showPage('register');
    } else if (path === '/') {
        if (authenticated) {
            showPage('feed');
        } else {
            window.location.href = '/login';
        }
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
            return data;
        }
        return { authenticated: false, errors: [] };
    } catch (error) {
        console.error('Auth check failed:', error);
        return { authenticated: false, errors: [] };
    }
}

function getFormValues(formId) {
    const form = document.getElementById(formId);
    if (!form) return null;
    
    return {
        email: form.querySelector('input[name="email"]')?.value || '',
        username: form.querySelector('input[name="nickname"]')?.value || '',
        firstName: form.querySelector('input[name="first_name"]')?.value || '',
        lastName: form.querySelector('input[name="last_name"]')?.value || '',
        gender: form.querySelector('select[name="gender"]')?.value || '',
        password: form.querySelector('input[name="password"]')?.value || '',
        confirmPassword: form.querySelector('input[name="confirm_password"]')?.value || '',
        age: parseInt(form.querySelector('input[name="age"]')?.value) || 0,
        termsAccepted: form.querySelector('input[name="terms"]')?.checked || false
    };
}

async function checkAvailability(email, username) {
    try {
        const response = await fetch('/api/reg/valid', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify({ email, username })
        });
        
        if (!response.ok) {
            throw new Error('Network response was not ok');
        }
        
        const data = await response.json();
        return data.errors || [];
        
    } catch (error) {
        console.error('Error checking availability:', error);
        return [];
    }
}

async function validateRegistration(email, username, firstName, lastName, gender, password, confirmPassword, age) {
    const errors = [];
    
    // Email validation
    if (!email || email.trim() === "") {
        errors.push("Email is required");
    } else if (!isValidEmail(email)) {
        errors.push("Invalid email format");
    }
    
    // Username validation
    if (!username || username.trim() === "") {
        errors.push("Username is required");
    } else if (username.trim().length < 3) {
        errors.push("Username must be at least 3 characters");
    }
    
    // First name validation
    if (!firstName || firstName.trim() === "") {
        errors.push("First name is required");
    }
    
    // Last name validation
    if (!lastName || lastName.trim() === "") {
        errors.push("Last name is required");
    }
    
    // Age validation
    if (age < 13) {
        errors.push("You must be at least 13 years old to register");
    }
    
    // Password validation
    if (!password || password.trim() === "") {
        errors.push("Password is required");
    } else if (password.length < 8) {
        errors.push("Password must be at least 8 characters");
    }
    
    // Password confirmation
    if (password !== confirmPassword) {
        errors.push("Passwords do not match");
    }

    const availabilityErrors = await checkAvailability(email, username);
    errors.push(...availabilityErrors);

    return errors;
}

function isValidEmail(email) {
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    return emailRegex.test(email);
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