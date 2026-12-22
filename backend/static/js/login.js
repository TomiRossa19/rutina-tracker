// backend/static/js/login.js

// Función helper para decodificar el payload del JWT
function decodeToken(token) {
    try {
        const payload = JSON.parse(atob(token.split('.')[1]));
        return payload;
    } catch (e) {
        console.error('Error al decodificar el token:', e);
        return null;
    }
}

document.getElementById('loginForm').addEventListener('submit', async function(event) {
    event.preventDefault();

    const form = event.target;
    const formData = new FormData(form);
    const data = Object.fromEntries(formData.entries());
    const notification = document.getElementById('notification');

    try {
        const response = await fetch('/auth/login', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                email_or_username: data.email_or_username,
                password: data.password
            })
        });

        const result = await response.json();

        if (response.ok && result.token) {
            // 1. Guardar el token
            localStorage.setItem('token', result.token);

            // ---  Decodificar el token para obtener el rol ---
            const decodedPayload = decodeToken(result.token);
            let userRole = 'User'; // Valor por defecto

            if (decodedPayload && decodedPayload.rol) {
                userRole = decodedPayload.rol;
                console.log("Rol del usuario:", userRole);
                // 2. Guardar el rol
                localStorage.setItem('userRole', userRole);
            } else {
                console.error("No se pudo obtener el rol del token. Asignando 'User'.");
                localStorage.setItem('userRole', 'User');
            }
            // --- FIN ---

            notification.className = 'alert alert-success';
            notification.textContent = '¡Inicio de sesión exitoso! Redirigiendo...';
            notification.style.display = 'block';

            // --- NUEVO: Redirigir según el rol ---
            setTimeout(() => {
                if (userRole === 'Admin') {
                    window.location.href = '/admin'; // Redirigir Admin al panel de admin
                } else {
                    window.location.href = '/user';  // Redirigir User al panel normal
                }
            }, 1000);

        } else {
            throw new Error(result.error || 'Ocurrió un error o no se recibió token.');
        }
    } catch (error) {
        notification.className = 'alert alert-danger';
        notification.textContent = error.message;
        notification.style.display = 'block';
    }
});