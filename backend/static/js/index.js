// backend/static/js/index.js

/**
 * Función para generar el HTML de la tarjeta de bienvenida del usuario.
 */
function generateWelcomeCard(user) {
    return `
        <a href="/user" class="user-welcome-card-link">
            <div class="user-welcome-card">
                <div class="user-avatar me-4">
                    <i class="bi bi-person-fill"></i>
                </div>
                <div class="user-info flex-grow-1">
                    <h4 class="mb-1">${user.nombre_usuario}</h4>
                    <p class="mb-2 text-muted">${user.email}</p>
                    <div class="user-status-badge">
                        <i class="bi bi-check-circle-fill"></i>
                        Sesión Activa
                    </div>
                </div>
            </div>
        </a>
        <div class="text-center mt-4">
            <button class="logout-button" onclick="logout()">
                <i class="bi bi-box-arrow-right"></i>
                Cerrar Sesión
            </button>
        </div>
    `;
}

/**
 * (NUEVO) Función para generar la tarjeta de bienvenida del Admin.
 */
function generateAdminWelcomeCard() {
    return `
        <a href="/admin" class="user-welcome-card-link">
            <div class="user-welcome-card">
                <div class="user-avatar me-4" style="background: linear-gradient(135deg, #6f42c1, #4a148c);">
                    <i class="bi bi-person-gear"></i>
                </div>
                <div class="user-info flex-grow-1">
                    <h4 class="mb-1">Panel de Administrador</h4>
                    <p class="mb-2 text-muted">Acceso a la gestión del sistema.</p>
                    <div class="user-status-badge" style="background-color: #6f42c1;">
                        <i class="bi bi-check-circle-fill"></i>
                        Sesión de Admin Activa
                    </div>
                </div>
            </div>
        </a>
        <div class="text-center mt-4">
            <button class="logout-button" onclick="logout()">
                <i class="bi bi-box-arrow-right"></i>
                Cerrar Sesión
            </button>
        </div>
    `;
}

/**
 * Función principal que se ejecuta al cargar la página.
 * (MODIFICADA CON LÓGICA DE ROLES)
 */
document.addEventListener('DOMContentLoaded', async function() {
    const token = localStorage.getItem('token');
    // Obtenemos el rol que guardamos en common.js
    const userRole = localStorage.getItem('userRole'); 
    const container = document.getElementById('index-content-container');

    // Si no hay token O no hay rol, se muestra el contenido por defecto.
    if (!token || !userRole || !container) {
        return;
    }

    container.style.opacity = '0'; // Ocultamos para evitar parpadeo

    // --- LÓGICA DE ROLES ---
    if (userRole === 'User') {
        // --- Comportamiento original para 'User' ---
        try {
            const response = await fetch('/user/users/me', {
                method: 'GET',
                headers: {
                    'Authorization': `Bearer ${token}`
                }
            });

            if (response.ok) {
                const user = await response.json();
                container.innerHTML = generateWelcomeCard(user);
            } else {
                // Si el token es inválido (o es de un Admin, lo cual es un error), limpiamos.
                localStorage.removeItem('token');
                localStorage.removeItem('userRole'); // Limpiar rol también
                updateHeader();
            }
        } catch (error) {
            console.error('Error al obtener datos del usuario:', error);
            localStorage.removeItem('token');
            localStorage.removeItem('userRole');
            updateHeader();
        } finally {
            container.style.transition = 'opacity 0.5s ease';
            container.style.opacity = '1';
        }

    } else if (userRole === 'Admin') {
        // --- NUEVO: Comportamiento para 'Admin' ---
        try {
            // No necesitamos un fetch, solo mostramos la tarjeta de admin
            container.innerHTML = generateAdminWelcomeCard();
        } catch (error) {
            console.error('Error al renderizar tarjeta de admin:', error);
        } finally {
            container.style.transition = 'opacity 0.5s ease';
            container.style.opacity = '1';
        }
    }
    // Si el rol no es ni 'User' ni 'Admin', no hace nada y se queda la página pública.
});