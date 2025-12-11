document.body.innerHTML = `
    <header id="main-header" style="display: none;">
        <nav>
            <a href="#" onclick="showPage('feed')">Home</a>
            <a href="#" onclick="showPage('chat')">Messages</a>
            <a href="#" onclick="showPage('profile')">Profile</a>
            <button onclick="logout()">Logout</button>
        </nav>
    </header>

    <main id="app-content">

        <section id="login-page" class="page" style="display: none;">
            <h2>Login</h2>
            <div class="error-message" id="login-error"></div>
            <form id="login-form" method="POST" action="/login">
                <input type="text" name="username" placeholder="Username or Email" required>
                <input type="password" name="password" placeholder="Password" required>
                <button type="submit">Login</button>
            </form>
            <p>Don't have an account? <a href="#" onclick="showPage('register')">Register</a></p>
        </section>


        <section id="register-page" class="page" style="display: none;">
            <h2>Register</h2>
            <div class="success-message" id="register-success"></div>
            <div class="error-message" id="register-error"></div>
            <form id="register-form" method="POST" autocomplete="off">
                <input type="text" name="nickname" placeholder="Nickname" required minlength="3" maxlength="30">
                <small>This will be your display name</small>
                
                <input type="email" name="email" placeholder="Email" required>
                
                <div class="form-row">
                    <input type="text" name="first_name" placeholder="First Name" required>
                    <input type="text" name="last_name" placeholder="Last Name" required>
                </div>
                
                <div class="form-row">
                    <input type="number" name="age" placeholder="Age" required min="13" max="120">
                    <select name="gender" required>
                        <option value="" disabled selected>Gender</option>
                        <option value="male">Male</option>
                        <option value="female">Female</option>
                    </select>
                </div>
                
                <input type="password" name="password" placeholder="Password" required minlength="8">
                <small>Minimum 8 characters</small>
                
                <input type="password" name="confirm_password" placeholder="Confirm Password" required minlength="6">
                
                <label class="form-label">
                    <input type="checkbox" name="terms" required>
                    I agree to the <a href="/terms" target="_blank">Terms of Service</a>
                </label>
                
                <button type="submit">Create Account</button>
            </form>
            
            <p>Already have an account? <a href="#" onclick="showPage('login')">Login</a></p>
        </section>


        <section id="feed-page" class="page" style="display: none;">
            <h2>Forum Feed</h2>
            <div id="posts-container"></div>
            <div id="new-post-form"></div>
        </section>



        <section id="chat-page" class="page" style="display: none;">
            <div class="chat-container">

                <div class="users-list">
                    <div class="users-list-header">
                        <h3>Messages</h3>
                        <span id="connection-status" class="connection-status connecting">Connecting...</span>
                    </div>
                    <div class="users-list-scroll" id="conversations-list">
                    </div>
                </div>


                <div class="chat-window">

                    <div class="chat-empty-state" id="chat-empty-state">
                        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                            <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"></path>
                        </svg>
                        <h3>Select a conversation</h3>
                        <p>Choose a user from the list to start messaging</p>
                    </div>


                    <div class="chat-active-content" id="chat-active-content" style="display: none;">

                        <div class="chat-header">
                            <button class="chat-back-button" onclick="closeMobileChat()">
                                ← Back
                            </button>
                            <div class="chat-header-info">
                                <div class="chat-header-avatar" id="chat-header-avatar">U</div>
                                <div class="chat-header-text">
                                    <h3 id="chat-header-name">User Name</h3>
                                    <span class="chat-header-status" id="chat-header-status">Online</span>
                                </div>
                            </div>
                        </div>


                        <div class="messages-container" id="messages-container">
                        </div>


                        <div class="typing-indicator" id="typing-indicator" style="display: none;">
                            <span>Typing</span>
                            <div class="typing-dots">
                                <span></span>
                                <span></span>
                                <span></span>
                            </div>
                        </div>


                        <div class="message-input-container">
                            <div class="max-length" id="max-length"></div>
                            <div class="input-row">
                                <div class="message-input-wrapper">
                                    <textarea 
                                        id="message-input" 
                                        class="message-input" 
                                        placeholder="Type a message..."
                                        rows="1"></textarea>
                                </div>
                                <button id="send-button" class="send-button">
                                    <span>Send</span>
                                </button>
                            </div>
                        </div>
                        <div id="character-counter" class="character-counter">
                            <span id="current-char-count">0</span>
                            <span>/</span>
                            <span id="max-char-count">8192</span>
                        </div>
                    </div>
                </div>
            </div>
        </section>


        <section id="profile-page" class="page" style="display: none;">
            <h2>Profile</h2>
            <div id="profile-content"></div>
        </section>
    </main>
`