function setupPostModal() {
    const modal = document.getElementById('create-post-modal');
    const newPostBtn = document.getElementById('new-post-btn');
    const closeBtn = document.getElementById('close-modal-btn');

    if (!modal || !newPostBtn || !closeBtn) return;

    newPostBtn.addEventListener('click', function () {
        modal.style.display = 'block';
        document.getElementById('create-post-form').reset();
        const errorContainer = document.getElementById('post-error');
        if (errorContainer) {
            errorContainer.innerHTML = '';
            errorContainer.style.display = 'none';
        }
    });

    closeBtn.addEventListener('click', function () {
        modal.style.display = 'none';
    });

    modal.addEventListener('click', function (e) {
        if (e.target === modal) {
            modal.style.display = 'none';
        }
    });
}

async function setupCreatePostForm() {
    const form = document.getElementById('create-post-form');
    if (!form) return;

    form.addEventListener('submit', async function (e) {
        e.preventDefault();

        const submitBtn = this.querySelector('button[type="submit"]');
        const originalText = submitBtn.textContent;
        submitBtn.textContent = 'Posting...';
        submitBtn.disabled = true;

        const formData = {
            title: form.querySelector('[name="title"]').value,
            content: form.querySelector('[name="content"]').value
        };

        try {
            const response = await fetch('/api/posts/create', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(formData)
            });

            if (response.ok) {
                document.getElementById('create-post-modal').style.display = 'none';
                form.reset();
                await loadPosts();
            } else {
                const data = await response.json();
                showErrors(data.errors, 'post');
            }
        } catch (error) {
            showErrors(['Failed to create post'], 'post');
        } finally {
            submitBtn.textContent = originalText;
            submitBtn.disabled = false;
        }
    });
}

async function loadPosts() {
    const postsContainer = document.getElementById('posts-container');
    if (!postsContainer) return;

    try {
        const response = await fetch('/api/posts', {
            method: 'GET',
            credentials: 'include'
        });

        if (response.ok) {
            const posts = await response.json();
            displayPosts(posts);
        } else {
            postsContainer.innerHTML = '<p>Failed to load posts</p>';
        }
    } catch (error) {
        console.error('Error loading posts:', error);
        postsContainer.innerHTML = '<p>Error loading posts</p>';
    }
}

// Display posts in the container
function displayPosts(posts) {
    const postsContainer = document.getElementById('posts-container');
    if (!postsContainer) return;

    if (!posts || posts.length === 0) {
        postsContainer.innerHTML = '<p style="text-align: center; color: #888; padding: 2rem;">No posts yet. Be the first to post!</p>';
        return;
    }

    postsContainer.innerHTML = '';

    posts.forEach(post => {
        const postCard = document.createElement('div');
        postCard.className = 'post-card';

        postCard.innerHTML = `
            <div class="post-header">
                <span class="post-author">${escapeHtml(post.author)}</span>
                <span class="post-date">${formatDate(post.created_at)}</span>
            </div>
            <div class="post-body">
                <h3 class="post-title">${escapeHtml(post.title)}</h3>
                <p class="post-content">${escapeHtml(post.content)}</p>
            </div>
            <div class="post-footer">
                <button class="like-btn" data-post-id="${post.id}">
                    <span>👍</span> Like
                </button>
                <button class="comment-btn" data-post-id="${post.id}">
                    <span>💬</span> Comment
                </button>
            </div>
        `;

        postsContainer.appendChild(postCard);
    });
}

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

function formatDate(dateString) {
    const date = new Date(dateString);
    return date.toLocaleDateString() + ' ' + date.toLocaleTimeString();
}

// Initialize when page loads
if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', function () {
        setupCreatePostForm();
        setupPostModal();
    });
} else {
    setupCreatePostForm();
    setupPostModal();
}