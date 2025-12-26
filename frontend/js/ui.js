let categories;
function showPage(pageName, skipHistory = false) {
    const pages = document.querySelectorAll('.page');
    pages.forEach(page => page.style.display = 'none');

    const targetPage = document.getElementById(`${pageName}-page`);
    if (targetPage) {
        targetPage.style.display = 'block';
    }

    const header = document.getElementById('main-header');
    const sidebar = document.getElementById('sidebar');
    if (pageName === 'login' || pageName === 'register' || pageName === '404' || pageName === 'terms') {
        header.style.display = 'none';
        if (sidebar) sidebar.style.display = 'none';
    } else if (pageName === 'chat') {
        if (typeof initializeChatIfNeeded === 'function') {
            initializeChatIfNeeded();
        }
        if (sidebar) sidebar.style.display = 'block';
    } else {
        header.style.display = 'block';
        if (sidebar) sidebar.style.display = 'block';
    }

    if (pageName === 'feed' && typeof loadPosts === 'function') {
        loadPosts();
    }

    if (pageName === 'profile' && typeof loadUserProfile === 'function') {
        loadUserProfile();
    }

    // Update URL without page reload
    if (!skipHistory) {
        const url = pageName === 'feed' ? '/home' : `/${pageName}`;
        window.history.pushState({ page: pageName }, '', url);
    }
}

// Handle browser back/forward buttons
window.addEventListener('popstate', function (event) {
    if (event.state && event.state.page) {
        showPage(event.state.page, true);
    } else {
        // If no state, determine from URL
        const path = window.location.pathname;
        const pageName = getPageFromPath(path);
        showPage(pageName, true);
    }
});

function getPageFromPath(path) {
    for (const category of categories) {
        if (path.toLowerCase() === `/r/${category}`) return 'feed';
    }
    if (path === '/' || path === '/home') return 'feed';
    if (path === '/login') return 'login';
    if (path === '/register') return 'register';
    if (path === '/chat') return 'chat';
    if (path === '/create-post') return 'create-post';
    if (path === '/profile') return 'profile';
    if (path === '/terms') return 'terms';
    return '404';
}

async function initUI() {
    setupLoginForm();
    setupRegisterForm();

    const path = window.location.pathname;
    if (path === '/terms') {
        showPage('terms', true);
        return;
    }

    // Check authentication and show page
    const authData = await getAuthStatus();
    console.log('Auth data:', authData);

    if (authData.authenticated) {
        categories = await getCategories();
        const pageName = getPageFromPath(path);
        showPage(pageName, true);
        document.getElementById('main-header').style.display = 'block';
        if (typeof loadCategoriesIntoSidebar === 'function') {
            loadCategoriesIntoSidebar();
        }
    } else {
        if (path === '/register' || path === '/register.html') {
            showPage('register', true);

            if (authData.errors && authData.errors.length > 0) {
                showErrors(authData.errors, 'register');
            }
        } else {
            showPage('login', true);
            window.history.pushState({ page: 'login' }, '', '/login');

            // Show errors in login container
            if (authData.errors && authData.errors.length > 0) {
                showErrors(authData.errors, 'login');
            }
        }
    }
}

function setupLoginForm() {
    const loginForm = document.getElementById('login-form');
    if (!loginForm) return;

    loginForm.addEventListener('submit', async function (e) {
        e.preventDefault();

        const submitBtn = this.querySelector('button[type="submit"]');
        const originalText = submitBtn.textContent;
        submitBtn.textContent = 'Logging in...';
        submitBtn.disabled = true;

        // Clear any previous errors
        const errorContainer = document.getElementById('login-error');
        if (errorContainer) {
            errorContainer.innerHTML = '';
            errorContainer.style.display = 'none';
        }

        try {
            const formData = new FormData(this);
            const loginData = {
                username: formData.get('username'),
                password: formData.get('password')
            };

            const response = await fetch('/login', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                credentials: 'include',
                body: JSON.stringify(loginData)
            });

            if (response.ok) {
                showPage('feed');
                document.getElementById('main-header').style.display = 'block';
                if (typeof loadCategoriesIntoSidebar === 'function') {
                    loadCategoriesIntoSidebar();
                }
            } else {
                const data = await response.json();
                if (data.errors && data.errors.length > 0) {
                    showErrors(data.errors, 'login');
                } else {
                    showErrors(['Invalid username or password'], 'login');
                }
            }
        } catch (error) {
            console.error('Login error:', error);
            showErrors(['An error occurred during login. Please try again.'], 'login');
        } finally {
            submitBtn.textContent = originalText;
            submitBtn.disabled = false;
        }
    });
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

function setupRegisterForm() {
    const registerForm = document.getElementById('register-form');
    if (registerForm) {
        registerForm.addEventListener('submit', async function (e) {
            e.preventDefault();

            const submitBtn = this.querySelector('button[type="submit"]');
            const originalText = submitBtn.textContent;
            submitBtn.textContent = 'Checking...';
            submitBtn.disabled = true;

            try {
                const formValues = getFormValues('register-form');

                if (!formValues) return;

                if (!formValues.termsAccepted) {
                    showErrors(["You must agree to the Terms of Service"], 'register');
                    return;
                }

                const validationErrors = await validateRegistration(
                    formValues.email,
                    formValues.username,
                    formValues.firstName,
                    formValues.lastName,
                    formValues.gender,
                    formValues.password,
                    formValues.confirmPassword,
                    formValues.age
                );

                if (validationErrors.length > 0) {
                    showErrors(validationErrors, 'register');
                    document.getElementById('register-success').style.display = 'none';
                } else {
                    const errorContainer = document.getElementById('register-error');
                    if (errorContainer) errorContainer.style.display = 'none';

                    const successContainer = document.getElementById('register-success');
                    if (successContainer) {
                        successContainer.textContent = 'All checks passed! Submitting...';
                        successContainer.style.display = 'block';
                    }

                    document.getElementById('register-form').submit();
                }
            } catch (error) {
                console.error('Validation error:', error);
                showErrors(['An error occurred during validation. Please try again.'], 'register');
            } finally {
                submitBtn.textContent = originalText;
                submitBtn.disabled = false;
            }
        });
    }
}

if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initUI);
} else {
    initUI();
}