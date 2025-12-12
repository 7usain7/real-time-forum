async function setupCreatePostForm() {
    const form = document.getElementById('create-post-form');
    if (!form) return;

    form.addEventListener('submit', async function (e) {
        e.preventDefault();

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
                showPage('feed');
            } else {
                const data = await response.json();
                showErrors(data.errors, 'post');
            }
        } catch (error) {
            showErrors(['Failed to create post'], 'post');
        }
    });
}

// Initialize when page loads
if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', setupCreatePostForm);
} else {
    setupCreatePostForm();
}