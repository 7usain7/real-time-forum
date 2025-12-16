async function loadUserProfile() {
    try {
        const response = await fetch('/api/profile', {
            method: 'GET',
            credentials: 'include'
        });

        if (!response.ok) {
            throw new Error('Failed to fetch profile');
        }

        const profile = await response.json();
        displayProfile(profile);
    } catch (error) {
        console.error('Error loading profile:', error);
        showProfileError();
    }
}

function displayProfile(profile) {
    const createdDate = new Date(profile.created_at).toLocaleDateString('en-US', {
        year: 'numeric',
        month: 'long',
        day: 'numeric'
    });

    // Update avatar
    const avatar = document.getElementById('profile-avatar');
    if (avatar) {
        avatar.textContent = profile.username.charAt(0).toUpperCase();
    }

    // Update profile fields
    const usernameElem = document.getElementById('profile-username');
    if (usernameElem) {
        usernameElem.textContent = '@' + profile.username;
    }

    const fullnameElem = document.getElementById('profile-fullname');
    if (fullnameElem) {
        fullnameElem.textContent = profile.first_name + ' ' + profile.last_name;
    }

    const emailElem = document.getElementById('profile-email');
    if (emailElem) {
        emailElem.textContent = profile.email;
    }

    const ageElem = document.getElementById('profile-age');
    if (ageElem) {
        ageElem.textContent = profile.age;
    }

    const genderElem = document.getElementById('profile-gender');
    if (genderElem) {
        genderElem.textContent = capitalizeFirst(profile.gender);
    }

    const createdElem = document.getElementById('profile-created');
    if (createdElem) {
        createdElem.textContent = createdDate;
    }
}

function showProfileError() {
    const fields = ['profile-username', 'profile-fullname', 'profile-email', 'profile-age', 'profile-gender', 'profile-created'];
    fields.forEach(id => {
        const elem = document.getElementById(id);
        if (elem) {
            elem.textContent = 'Failed to load';
        }
    });
}

function capitalizeFirst(str) {
    if (!str) return '';
    return str.charAt(0).toUpperCase() + str.slice(1).toLowerCase();
}
