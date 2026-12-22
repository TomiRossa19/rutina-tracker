// backend/static/js/register.js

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

document.getElementById('registerForm').addEventListener('submit', async function(event) {
    event.preventDefault();

    const form = event.target;
    const submitButton = form.querySelector('button[type="submit"]');
    const notification = document.getElementById('notification');

    submitButton.disabled = true;
    submitButton.textContent = 'Registrando...';

    const password = form.password.value;
    const confirmPassword = form.confirmPassword.value;

    if (password !== confirmPassword) {
        notification.className = 'alert alert-warning';
        notification.textContent = 'Las contraseñas no coinciden.';
        notification.style.display = 'block';
        submitButton.disabled = false;
        submitButton.textContent = 'Registrarse';
        return;
    }

    const formData = new FormData(form);
    const data = Object.fromEntries(formData.entries());

    try {
        const response = await fetch('/auth/register', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                nombre_usuario: data.username,
                email: data.email,
                password: data.password
            })
        });

        const result = await response.json();

        if (response.ok && result.token) {
            // 1. Guardamos el token
            localStorage.setItem('token', result.token);

            // 2. Decodificamos y guardamos el rol (siempre será 'User' al registrarse)
            const decodedPayload = decodeToken(result.token);
            if (decodedPayload && decodedPayload.rol) {
                localStorage.setItem('userRole', decodedPayload.rol);
            } else {
                localStorage.setItem('userRole', 'User'); // Valor por defecto
            }

            notification.className = 'alert alert-success';
            notification.textContent = '¡Registro exitoso! Redirigiendo a tu panel...';
            notification.style.display = 'block';
            
            // 3. Redirigimos al panel de usuario (CORREGIDO)
            setTimeout(() => { window.location.href = '/user'; }, 200);
            
        } else {
            throw new Error(result.error || 'Error en el registro.');
        }
    } catch (error) {
        notification.className = 'alert alert-danger';
        notification.textContent = error.message;
        notification.style.display = 'block';
        submitButton.disabled = false;
        submitButton.textContent = 'Registrarse';
    }
});