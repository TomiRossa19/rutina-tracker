// backend/static/js/profile.js

document.addEventListener('DOMContentLoaded', function() {
    const token = localStorage.getItem('token');
    let currentUserId = null; // Variable para guardar el ID del usuario

    // --- Selectores de Elementos ---
    const elements = {
        usernameSpan: document.getElementById('profile-username'),
        emailSpan: document.getElementById('profile-email'),
        pesoSpan: document.getElementById('profile-peso'),
        alturaSpan: document.getElementById('profile-altura'),
        nivelSpan: document.getElementById('profile-nivel'),
        objetivoSpan: document.getElementById('profile-objetivo'),
        fechaNacimientoSpan: document.getElementById('profile-fecha-nacimiento'),
        profileNotification: document.getElementById('profile-notification'),
        // Modal Editar Perfil
        editProfileModalEl: document.getElementById('editProfileModal'),
        editProfileForm: document.getElementById('editProfileForm'),
        editProfileNotification: document.getElementById('edit-profile-notification'),
        editUsernameInput: document.getElementById('edit-username'),
        editEmailInput: document.getElementById('edit-email'),
        editPesoInput: document.getElementById('edit-peso'),
        editAlturaInput: document.getElementById('edit-altura'),
        editNivelSelect: document.getElementById('edit-nivel'),
        editObjetivoSelect: document.getElementById('edit-objetivo'),
        // Modal Cambiar Contraseña
        changePasswordModalEl: document.getElementById('changePasswordModal'),
        changePasswordForm: document.getElementById('changePasswordForm'),
        changePasswordNotification: document.getElementById('change-password-notification'),
        newPasswordInput: document.getElementById('new-password'),
        confirmNewPasswordInput: document.getElementById('confirm-new-password'),
    };

    // Bootstrap Modals Instances (para poder cerrarlos desde JS)
    const editProfileModal = elements.editProfileModalEl ? new bootstrap.Modal(elements.editProfileModalEl) : null;
    const changePasswordModal = elements.changePasswordModalEl ? new bootstrap.Modal(elements.changePasswordModalEl) : null;

    // --- Funciones Auxiliares ---
    function showNotification(element, message, type = 'danger') {
        if (element) {
            element.className = `alert alert-${type}`;
            element.textContent = message;
            element.style.display = 'block';
        }
    }

    function hideNotification(element) {
        if (element) {
            element.style.display = 'none';
        }
    }

    // --- Carga Inicial de Datos del Perfil ---
    async function loadProfileData() {
        if (!token) {
            window.location.href = '/login';
            return;
        }

        try {
            const response = await fetch('/user/users/me', {
                method: 'GET',
                headers: { 'Authorization': `Bearer ${token}` }
            });

            if (response.ok) {
                const user = await response.json();
                currentUserId = user.id; // ¡Guardamos el ID!

                elements.usernameSpan.textContent = user.nombre_usuario || 'No especificado';
                elements.emailSpan.textContent = user.email || 'No especificado';
                elements.pesoSpan.textContent = user.peso > 0 ? user.peso.toString() : 'No especificado';
                elements.alturaSpan.textContent = user.altura > 0 ? user.altura.toString() : 'No especificado';
                elements.nivelSpan.textContent = user.nivel_experiencia || 'No especificado';
                elements.objetivoSpan.textContent = user.objetivo || 'No especificado';
                if (user.fecha_nacimiento) {
                    const fecha = new Date(user.fecha_nacimiento);
                    elements.fechaNacimientoSpan.textContent = fecha.toLocaleDateString('es-AR');
                } else {
                    elements.fechaNacimientoSpan.textContent = 'No especificado';
                }

                // Pre-rellenar el formulario de edición
                elements.editUsernameInput.value = user.nombre_usuario || '';
                elements.editEmailInput.value = user.email || '';
                elements.editPesoInput.value = user.peso > 0 ? user.peso : '';
                elements.editAlturaInput.value = user.altura > 0 ? user.altura : '';
                elements.editNivelSelect.value = user.nivel_experiencia || '';
                elements.editObjetivoSelect.value = user.objetivo || '';

            } else {
                showNotification(elements.profileNotification, 'Error al cargar los datos del perfil.');
                if (response.status === 401) {
                    localStorage.removeItem('token'); window.location.href = '/login';
                }
            }
        } catch (error) {
            showNotification(elements.profileNotification, 'Error de conexión al cargar el perfil.');
            console.error('Error fetching profile:', error);
        }
    }

    // --- Manejo del Formulario Editar Perfil ---
    if (elements.editProfileForm) {
        elements.editProfileForm.addEventListener('submit', async function(event) {
            event.preventDefault();
            hideNotification(elements.editProfileNotification);

            if (!currentUserId) {
                showNotification(elements.editProfileNotification, 'Error: No se pudo identificar al usuario.');
                return;
            }

            const formData = new FormData(elements.editProfileForm);
            // Convertimos FormData a un objeto JSON compatible con el DTO
            const data = {
                nombre_usuario: formData.get('nombre_usuario'),
                email: formData.get('email'),
                fecha_nacimiento: new Date(formData.get('fecha_nacimiento')).toISOString(),
                peso: parseFloat(formData.get('peso')),
                altura: parseFloat(formData.get('altura')),
                nivel_experiencia: formData.get('nivel_experiencia'),
                objetivo: formData.get('objetivo')
            };

            try {
                const response = await fetch(`/user/users/me`, {
                    method: 'PUT',
                    headers: {
                        'Authorization': `Bearer ${token}`,
                        'Content-Type': 'application/json'
                    },
                    body: JSON.stringify(data)
                });

                const result = await response.json();

                if (response.ok) {
                    showNotification(elements.editProfileNotification, 'Perfil actualizado correctamente.', 'success');
                    await loadProfileData(); // Recargar datos en la página principal
                    setTimeout(() => {
                        editProfileModal.hide(); // Cerrar el modal
                        hideNotification(elements.editProfileNotification); // Ocultar notif del modal
                    }, 1500); // Esperar un poco para que el usuario vea el mensaje
                } else {
                    throw new Error(result.error || 'Error al actualizar el perfil.');
                }
            } catch (error) {
                showNotification(elements.editProfileNotification, error.message);
                console.error('Error updating profile:', error);
            }
        });
    }

    // --- Manejo del Formulario Cambiar Contraseña ---
    if (elements.changePasswordForm) {
        elements.changePasswordForm.addEventListener('submit', async function(event) {
            event.preventDefault();
            hideNotification(elements.changePasswordNotification);

            if (!currentUserId) {
                showNotification(elements.changePasswordNotification, 'Error: No se pudo identificar al usuario.');
                return;
            }

            const currentPassword = document.getElementById('current-password').value;
            const newPassword = elements.newPasswordInput.value;
            const confirmNewPassword = elements.confirmNewPasswordInput.value;

            if (newPassword !== confirmNewPassword) {
                showNotification(elements.changePasswordNotification, 'Las nuevas contraseñas no coinciden.');
                return;
            }
            if (newPassword.length < 6) {
                 showNotification(elements.changePasswordNotification, 'La nueva contraseña debe tener al menos 6 caracteres.');
                return;
            }

            const data = {
                current_password: currentPassword,
                new_password: newPassword
            };

            try {
                const response = await fetch(`/user/users/me/password`, {
                    method: 'PATCH',
                    headers: {
                        'Authorization': `Bearer ${token}`,
                        'Content-Type': 'application/json'
                    },
                    body: JSON.stringify(data)
                });

                const result = await response.json();

                if (response.ok) {
                    showNotification(elements.changePasswordNotification, 'Contraseña actualizada correctamente.', 'success');
                    elements.changePasswordForm.reset(); // Limpiar formulario
                     setTimeout(() => {
                        changePasswordModal.hide(); // Cerrar el modal
                        hideNotification(elements.changePasswordNotification);
                    }, 1500);
                } else {
                    throw new Error(result.error || 'Error al cambiar la contraseña.');
                }
            } catch (error) {
                showNotification(elements.changePasswordNotification, error.message);
                console.error('Error changing password:', error);
            }
        });
    }

    // Cargar los datos del perfil al iniciar la página
    loadProfileData();
});