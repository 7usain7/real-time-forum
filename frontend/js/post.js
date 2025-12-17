let allCategories = [];

function setupPostModal() {
    const modal = document.getElementById('create-post-modal');
    const newPostBtn = document.getElementById('new-post-btn');
    const closeBtn = document.getElementById('close-modal-btn');

    if (!modal || !newPostBtn || !closeBtn) return;

    newPostBtn.addEventListener('click', async function () {
        modal.style.display = 'block';
        document.getElementById('create-post-form').reset();
        const errorContainer = document.getElementById('post-error');
        if (errorContainer) {
            errorContainer.innerHTML = '';
            errorContainer.style.display = 'none';
        }
        // Clear Validation errors
        const titleError = document.getElementById('title-error');
        const contentError = document.getElementById('content-error');
        const categoriesError = document.getElementById('categories-error');
        const titleInput = document.querySelector('[name="title"]');
        const contentInput = document.querySelector('[name="content"]');
        if (titleError) {
            titleError.textContent = '';
            titleError.classList.remove('show');
        }
        if (contentError) {
            contentError.textContent = '';
            contentError.classList.remove('show');
        }
        if (categoriesError) {
            categoriesError.textContent = '';
            categoriesError.classList.remove('show');
        }
        if (titleInput) titleInput.classList.remove('error');
        if (contentInput) contentInput.classList.remove('error');

        await loadCategories();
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

async function loadCategories() {
    try {
        const response = await fetch('/api/categories', {
            method: 'GET',
            credentials: 'include'
        });

        if (response.ok) {
            allCategories = await response.json();
            displayCategories(allCategories);
        }
    } catch (error) {
        console.error('Error loading categories:', error);
    }
}

function displayCategories(categories) {
    const container = document.getElementById('categories-container');
    if (!container) return;

    container.innerHTML = '';

    categories.forEach(category => {
        const checkboxItem = document.createElement('div');
        checkboxItem.className = 'category-checkbox-item';

        const checkbox = document.createElement('input');
        checkbox.type = 'checkbox';
        checkbox.id = `category-${category.id}`;
        checkbox.name = 'categories';
        checkbox.value = category.id;

        const label = document.createElement('label');
        label.htmlFor = `category-${category.id}`;
        label.textContent = category.name;

        checkboxItem.appendChild(checkbox);
        checkboxItem.appendChild(label);
        container.appendChild(checkboxItem);
    });
}

async function setupCreatePostForm() {
    const form = document.getElementById('create-post-form');
    if (!form) return;

    const titleInput = form.querySelector('[name="title"]');
    const contentInput = form.querySelector('[name="content"]');
    const titleError = document.getElementById('title-error');
    const contentError = document.getElementById('content-error');
    const submitBtn = form.querySelector('button[type="submit"]');

    // Check if form is valid
    function validateFormInputs() {
        const titleValid = titleInput.value.length <= 128;
        const contentValid = contentInput.value.length <= 512;
        const isValid = titleValid && contentValid;
        submitBtn.disabled = !isValid;
        return isValid;
    }

    // Real-time validation for title
    titleInput.addEventListener('input', function () {
        const value = this.value;
        if (value.length > 128) {
            titleError.textContent = 'Title is too long (max 128 characters)';
            titleError.classList.add('show');
            this.classList.add('error');
        } else {
            titleError.textContent = '';
            titleError.classList.remove('show');
            this.classList.remove('error');
        }
        validateFormInputs();
    });

    // Real-time validation for content
    contentInput.addEventListener('input', function () {
        const value = this.value;
        if (value.length > 512) {
            contentError.textContent = 'Content is too long (max 512 characters)';
            contentError.classList.add('show');
            this.classList.add('error');
        } else {
            contentError.textContent = '';
            contentError.classList.remove('show');
            this.classList.remove('error');
        }
        validateFormInputs();
    });

    form.addEventListener('submit', async function (e) {
        e.preventDefault();

        const submitBtn = this.querySelector('button[type="submit"]');
        const originalText = submitBtn.textContent;
        submitBtn.textContent = 'Posting...';
        submitBtn.disabled = true;

        // Get selected categories
        const selectedCategories = Array.from(
            document.querySelectorAll('input[name="categories"]:checked')
        ).map(checkbox => parseInt(checkbox.value));

        const categoriesError = document.getElementById('categories-error');

        if (selectedCategories.length === 0) {
            categoriesError.textContent = 'Please select at least one category';
            categoriesError.classList.add('show');
            submitBtn.textContent = originalText;
            submitBtn.disabled = false;
            return;
        } else {
            categoriesError.textContent = '';
            categoriesError.classList.remove('show');
        }

        const formData = {
            title: titleInput.value,
            content: contentInput.value,
            categories: selectedCategories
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
                // Clear validation errors
                titleError.textContent = '';
                titleError.classList.remove('show');
                contentError.textContent = '';
                contentError.classList.remove('show');
                categoriesError.textContent = '';
                categoriesError.classList.remove('show');
                titleInput.classList.remove('error');
                contentInput.classList.remove('error');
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
            const path = window.location.pathname.split('/');
            if (path.length === 3) {
                categoryNames = await getCategories();
                if (path[1] === 'r' && categoryNames.includes(path[2].toLowerCase())) {
                    let categoryID = categoryNames.indexOf(path[2]) + 1;
                    filterAndSortPosts(categoryID);
                }
            } else {
                displayPosts(posts);
            }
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
    const template = document.getElementById('post-card-template');

    posts.forEach(post => {
        // Clone the template
        const postCard = template.content.cloneNode(true);

        // Fill in the data
        postCard.querySelector('.post-author').textContent = post.author;
        postCard.querySelector('.post-date').textContent = formatDate(post.created_at);
        postCard.querySelector('.post-title').textContent = post.title;
        postCard.querySelector('.post-content').textContent = post.content;

        // Display categories
        const categoriesContainer = postCard.querySelector('.post-categories');
        if (categoriesContainer && post.categories && post.categories.length > 0) {
            post.categories.forEach(category => {
                const categoryTag = document.createElement('span');
                categoryTag.className = 'category-tag';
                categoryTag.textContent = category.name;
                categoriesContainer.appendChild(categoryTag);
            });
        }

        // Set data attributes
        const upvoteBtn = postCard.querySelector('.upvote-btn');
        const downvoteBtn = postCard.querySelector('.downvote-btn');
        const commentBtn = postCard.querySelector('.comment-btn');

        upvoteBtn.dataset.postId = post.id;
        downvoteBtn.dataset.postId = post.id;
        commentBtn.dataset.postId = post.id;

        postsContainer.appendChild(postCard);

        // Get the actual element that was just added (since cloneNode gives a DocumentFragment)
        const addedCard = postsContainer.lastElementChild;

        loadVoteCounts(post.id, addedCard);
        loadCommentCount(post.id, addedCard);
    });

    attachVoteHandlers();
    attachCommentHandlers();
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

async function loadVoteCounts(postId, postCard) {
    try {
        const response = await fetch(`/api/votes?target_type=post&target_id=${postId}`, {
            method: 'GET',
            credentials: 'include'
        });

        if (response.ok) {
            const data = await response.json();
            const upvoteCount = postCard.querySelector('.upvote-count');
            const downvoteCount = postCard.querySelector('.downvote-count');
            if (upvoteCount) upvoteCount.textContent = data.like_count || 0;
            if (downvoteCount) downvoteCount.textContent = data.dislike_count || 0;
        }
    } catch (error) {
        console.error('Error loading vote counts:', error);
    }
}

async function loadCommentCount(postId, postCard) {
    try {
        const response = await fetch(`/api/comments/count?post_id=${postId}`, {
            method: 'GET',
            credentials: 'include'
        });

        if (response.ok) {
            const data = await response.json();
            const commentCount = postCard.querySelector('.comment-count');
            if (commentCount) commentCount.textContent = data.count || 0;
        }
    } catch (error) {
        console.error('Error loading comment count:', error);
    }
}

function attachVoteHandlers() {
    document.querySelectorAll('.upvote-btn, .downvote-btn').forEach(button => {
        button.addEventListener('click', async function (e) {
            e.preventDefault();
            const postId = parseInt(this.dataset.postId);
            const targetType = this.dataset.targetType || 'post';
            const voteType = this.classList.contains('upvote-btn') ? 1 : -1;

            try {
                const response = await fetch('/api/vote', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    credentials: 'include',
                    body: JSON.stringify({
                        target_type: targetType,
                        target_id: postId,
                        vote_type: voteType
                    })
                });

                if (response.ok) {
                    const data = await response.json();
                    const postCard = this.closest('.post-card') || this.closest('.comment-item');
                    const upvoteCount = postCard.querySelector('.upvote-count');
                    const downvoteCount = postCard.querySelector('.downvote-count');
                    if (upvoteCount) upvoteCount.textContent = data.like_count || 0;
                    if (downvoteCount) downvoteCount.textContent = data.dislike_count || 0;
                }
            } catch (error) {
                console.error('Error voting:', error);
            }
        });
    });
}

function attachCommentHandlers() {
    document.querySelectorAll('.comment-btn').forEach(button => {
        button.addEventListener('click', function (e) {
            e.preventDefault();
            const postId = parseInt(this.dataset.postId);
            openCommentsModal(postId);
        });
    });
}

async function openCommentsModal(postId) {
    const modal = document.getElementById('comments-modal');
    if (!modal) return;

    // Clear previous content and errors
    const commentInput = document.getElementById('comment-input');
    const commentError = document.getElementById('comment-error');
    const commentsList = document.getElementById('comments-list');

    if (commentInput) {
        commentInput.value = '';
        commentInput.classList.remove('error');
    }
    if (commentError) {
        commentError.textContent = '';
        commentError.classList.remove('show');
    }
    if (commentsList) {
        commentsList.innerHTML = '';
    }

    modal.style.display = 'block';
    modal.dataset.postId = postId;

    const closeBtn = document.getElementById('close-comments-btn');
    if (closeBtn && !closeBtn.dataset.initialized) {
        closeBtn.dataset.initialized = 'true';
        closeBtn.addEventListener('click', () => {
            modal.style.display = 'none';
        });
    }

    if (!modal.dataset.initialized) {
        modal.dataset.initialized = 'true';
        modal.addEventListener('click', (e) => {
            if (e.target === modal) {
                modal.style.display = 'none';
            }
        });
    }

    const commentSubmitBtn = document.getElementById('submit-comment-btn');
    if (commentInput && !commentInput.dataset.initialized) {
        commentInput.dataset.initialized = 'true';

        // Real-time validation for comment
        commentInput.addEventListener('input', function () {
            const value = this.value;
            if (value.length > 500) {
                commentError.textContent = 'Comment is too long (max 500 characters)';
                commentError.classList.add('show');
                this.classList.add('error');
                commentSubmitBtn.disabled = true;
            } else {
                commentError.textContent = '';
                commentError.classList.remove('show');
                this.classList.remove('error');
                commentSubmitBtn.disabled = false;
            }
        });
    }

    if (commentSubmitBtn && !commentSubmitBtn.dataset.initialized) {
        commentSubmitBtn.dataset.initialized = 'true';
        commentSubmitBtn.addEventListener('click', () => {
            const currentPostId = modal.dataset.postId;
            if (currentPostId) {
                submitComment(parseInt(currentPostId));
            }
        });
    }

    loadComments(postId);
}

async function loadComments(postId) {
    const commentsList = document.getElementById('comments-list');
    if (!commentsList) return;

    try {
        const response = await fetch(`/api/comments?post_id=${postId}`, {
            method: 'GET',
            credentials: 'include'
        });

        if (response.ok) {
            const comments = await response.json();
            displayComments(comments);
        } else {
            commentsList.innerHTML = '<p>Failed to load comments</p>';
        }
    } catch (error) {
        console.error('Error loading comments:', error);
        commentsList.innerHTML = '<p>Error loading comments</p>';
    }
}

function displayComments(comments) {
    const commentsList = document.getElementById('comments-list');
    if (!commentsList) return;

    if (!comments || comments.length === 0) {
        commentsList.innerHTML = '<p class="no-comments">No comments yet. Be the first to comment!</p>';
        return;
    }

    commentsList.innerHTML = '';
    const template = document.getElementById('comment-item-template');

    comments.forEach(comment => {
        const commentItem = template.content.cloneNode(true);

        // Fill in the data
        commentItem.querySelector('.comment-author').textContent = comment.username;
        commentItem.querySelector('.comment-date').textContent = formatDate(comment.created_at);
        commentItem.querySelector('.comment-body p').textContent = comment.body;

        // Set data attributes and vote counts
        const upvoteBtn = commentItem.querySelector('.upvote-btn');
        const downvoteBtn = commentItem.querySelector('.downvote-btn');

        upvoteBtn.dataset.postId = comment.id;
        downvoteBtn.dataset.postId = comment.id;

        commentItem.querySelector('.upvote-count').textContent = comment.like_count || 0;
        commentItem.querySelector('.downvote-count').textContent = comment.dislike_count || 0;

        commentsList.appendChild(commentItem);
    });

    attachVoteHandlers();
}

async function submitComment(postId) {
    const commentInput = document.getElementById('comment-input');
    const submitBtn = document.getElementById('submit-comment-btn');
    const commentError = document.getElementById('comment-error');

    if (!commentInput || !submitBtn) return;

    const body = commentInput.value.trim();
    if (!body) {
        commentError.textContent = 'Please enter a comment';
        commentError.classList.add('show');
        commentInput.classList.add('error');
        return;
    }

    if (body.length > 500) {
        commentError.textContent = 'Comment is too long (max 500 characters)';
        commentError.classList.add('show');
        commentInput.classList.add('error');
        return;
    }

    submitBtn.disabled = true;
    submitBtn.textContent = 'Posting...';

    try {
        const response = await fetch('/api/comments/create', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            credentials: 'include',
            body: JSON.stringify({
                post_id: postId,
                body: body
            })
        });

        if (response.ok) {
            commentInput.value = '';
            commentError.textContent = '';
            commentError.classList.remove('show');
            commentInput.classList.remove('error');
            submitBtn.disabled = false;
            await loadComments(postId);
            updatePostCommentCount(postId);
        } else {
            const data = await response.json();
            commentError.textContent = data.error || 'Failed to post comment';
            commentError.classList.add('show');
        }
    } catch (error) {
        console.error('Error posting comment:', error);
        commentError.textContent = 'Failed to post comment';
        commentError.classList.add('show');
    } finally {
        submitBtn.disabled = false;
        submitBtn.textContent = 'Post Comment';
    }
}

async function updatePostCommentCount(postId) {
    try {
        const response = await fetch(`/api/comments/count?post_id=${postId}`, {
            method: 'GET',
            credentials: 'include'
        });

        if (response.ok) {
            const data = await response.json();
            const commentBtn = document.querySelector(`[data-post-id="${postId}"].comment-btn`);
            if (commentBtn) {
                const commentCount = commentBtn.querySelector('.comment-count');
                if (commentCount) commentCount.textContent = data.count || 0;
            }
        }
    } catch (error) {
        console.error('Error updating comment count:', error);
    }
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