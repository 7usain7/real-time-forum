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
    } else if (pageName === 'chat') {
        if (typeof initializeChatIfNeeded === 'function') {
            initializeChatIfNeeded();
        }
    } else {
        header.style.display = 'block';
    }
}

async function initUI() {
    const authData = await getAuthStatus();
    console.log('Auth data:', authData);
    
    if (authData.authenticated) {
        showPage('feed');
        document.getElementById('main-header').style.display = 'block';
    } else {
        const path = window.location.pathname;
        if (path === '/register' || path === '/register.html') {
            showPage('register');
            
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

function setupRegisterForm() {
    const registerForm = document.getElementById('register-form');
    if (registerForm) {
        registerForm.addEventListener('submit', async function(e) {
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