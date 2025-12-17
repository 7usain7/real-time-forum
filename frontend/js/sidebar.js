let selectedCategoryId = null;
let selectedSort = 'latest';

function initializeSidebar() {
    const sidebar = document.getElementById('sidebar');
    const toggleBtn = document.getElementById('sidebar-toggle');
    const categoryFilter = document.getElementById('category-filter');
    const sortFilter = document.getElementById('sort-filter');

    if (!sidebar || !toggleBtn) return;

    // Toggle sidebar on button click
    toggleBtn.addEventListener('click', (e) => {
        e.stopPropagation();
        sidebar.classList.toggle('collapsed');
        // Save state to localStorage
        localStorage.setItem('sidebarCollapsed', sidebar.classList.contains('collapsed'));
    });

    // Restore sidebar state from localStorage
    const isCollapsed = localStorage.getItem('sidebarCollapsed') === 'true';
    if (isCollapsed) {
        sidebar.classList.add('collapsed');
    } else {
        sidebar.classList.remove('collapsed');
    }

    // Close sidebar when clicking outside on mobile
    document.addEventListener('click', (e) => {
        if (window.innerWidth <= 768) {
            if (!sidebar.contains(e.target) && !sidebar.classList.contains('collapsed')) {
                sidebar.classList.add('collapsed');
                localStorage.setItem('sidebarCollapsed', 'true');
            }
        }
    });

    // Prevent closing when clicking inside sidebar
    sidebar.addEventListener('click', (e) => {
        e.stopPropagation();
    });

    // Load categories into dropdown
    loadCategoriesIntoSidebar();

    // Category filter change handler
    if (categoryFilter) {
        categoryFilter.addEventListener('change', (e) => {
            selectedCategoryId = e.target.value ? parseInt(e.target.value) : null;
            const categoryName = e.target.options[e.target.selectedIndex].text;
            const url = categoryName === 'All Categories' ? '/home' : `/r/${categoryName}`;
            window.history.pushState({ page: categoryName }, '', url);
            filterAndSortPosts();
        });
    }

    // Sort filter change handler
    if (sortFilter) {
        sortFilter.addEventListener('change', (e) => {
            selectedSort = e.target.value;
            filterAndSortPosts();
        });
    }
}

async function loadCategoriesIntoSidebar() {
    try {
        const status = await getAuthStatus();
        if (!status.authenticated) {
            return;
        }
        const response = await fetch('/api/categories', {
            method: 'GET',
            credentials: 'include'
        });

        if (response.ok) {
            const categories = await response.json();
            const categoryFilter = document.getElementById('category-filter');

            if (categoryFilter) {
                // Clear existing options except "All Categories"
                categoryFilter.innerHTML = '<option value="">All Categories</option>';

                // Add categories to dropdown
                categories.forEach(category => {
                    const option = document.createElement('option');
                    option.value = category.id;
                    option.textContent = category.name;
                    categoryFilter.appendChild(option);
                });
            }
        }
    } catch (error) {
        console.error('Error loading categories for sidebar:', error);
    }
}

async function filterAndSortPosts(categoryID = null) {
    const postsContainer = document.getElementById('posts-container');
    if (!postsContainer) return;

    try {
        const response = await fetch('/api/posts', {
            method: 'GET',
            credentials: 'include'
        });

        if (response.ok) {
            let posts = await response.json();

            // Filter by category if selected
            if (selectedCategoryId || categoryID) {
                posts = posts.filter(post => {
                    return post.categories && post.categories.some(cat => cat.id === selectedCategoryId || cat.id === categoryID);
                });
            }

            // Sort posts
            if (selectedSort === 'latest') {
                posts.sort((a, b) => new Date(b.created_at) - new Date(a.created_at));
            } else if (selectedSort === 'oldest') {
                posts.sort((a, b) => new Date(a.created_at) - new Date(b.created_at));
            }

            // Display filtered and sorted posts
            displayPosts(posts);
        }
    } catch (error) {
        console.error('Error filtering posts:', error);
    }
}

async function getCategories() {
    const response = await fetch('/api/categories', {
        method: 'GET',
        credentials: 'include'
    });
    let categoryNames = [];
    if (response.ok) {
        const categories = await response.json();
        categories.forEach(category => {
            if (category && category.name) {
                categoryNames.push(category.name.toLowerCase());
            }
        });
    }
    return categoryNames;
}

// Initialize sidebar when DOM is loaded
if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initializeSidebar);
} else {
    initializeSidebar();
}
