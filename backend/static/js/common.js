/**
 * Actualiza la barra de navegación para mostrar los botones correctos
 * si el usuario está autenticado o no.
 */
function updateHeader() {
    const authSection = document.getElementById('auth-section');
    if (!authSection) return;

    const token = localStorage.getItem('token');
    const userRole = localStorage.getItem('userRole'); 

    if (token) {
        if (userRole === 'Admin') {
            // Admin autenticado:
            authSection.innerHTML = `
                <li class="nav-item"><a class="nav-link" href="/admin">Panel Admin</a></li>
                <li class="nav-item">
                    <a class="nav-link text-danger" href="#" onclick="logout()">
                        <i class="bi bi-box-arrow-right me-1"></i>Cerrar Sesión
                    </a>
                </li>
            `;
        } else if (userRole === 'User'){
            // Usuario autenticado:
            authSection.innerHTML = `
                <li class="nav-item"><a class="nav-link" href="/user">Mi Panel</a></li>
                <li class="nav-item"><a class="nav-link" href="/exercises/catalog">Ejercicios</a></li>
                <li class="nav-item"><a class="nav-link" href="/profile">Perfil</a></li>
                <li class="nav-item">
                    <a class="nav-link text-danger" href="#" onclick="logout()">
                        <i class="bi bi-box-arrow-right me-1"></i>Cerrar Sesión
                    </a>
                </li>
            `;
        }
        
    } else {
        // Usuario no autenticado:
        authSection.innerHTML = `
            <li class="nav-item">
                <a class="nav-link" href="/login">
                    <i class="bi bi-box-arrow-in-right me-1"></i>Iniciar Sesión
                </a>
            </li>
            <li class="nav-item">
                <a class="nav-link" href="/register">
                    <i class="bi bi-person-plus me-1"></i>Registrarse
                </a>
            </li>
        `;
    }
}

/**
 * Cierra la sesión del usuario eliminando el token y redirigiendo al login.
 */
function logout() {
    if (confirm('¿Estás seguro de que quieres cerrar sesión?')) {
        localStorage.removeItem('token');
        localStorage.removeItem('userRole'); // <-- ¡Importante! Limpiar el rol también.
        
        updateHeader(); 
        
        window.location.href = '/';
    }
}

// Ejecutar updateHeader() tan pronto como el contenido de la página se cargue
document.addEventListener('DOMContentLoaded', updateHeader);