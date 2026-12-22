// REC_Coders/backend/static/js/admin-dashboard.js

document.addEventListener("DOMContentLoaded", async () => {
  const token = localStorage.getItem("token");
  const userRole = localStorage.getItem("userRole");

  // --- 🛡️ GUARDIA DE SEGURIDAD ---
  if (!token) {
    return (window.location.href = "/login");
  }

  if (userRole !== "Admin") {
    return (window.location.href = "/user");
  }
  // --- FIN DE LA GUARDIA ---

  // --- Selectores de elementos del Dashboard ---
  const elements = {
    adminNotification: document.getElementById("admin-notification"),
    totalUsuariosEl: document.getElementById("stats-total-usuarios"),
    ejerciciosPopularesEl: document.getElementById(
      "stats-ejercicios-populares"
    ),
  };

  // --- Función para mostrar notificaciones ---
  function showNotification(
    element,
    message,
    type = "danger",
    duration = 4000
  ) {
    if (element) {
      element.className = `alert alert-${type}`;
      element.textContent = message;
      element.style.display = "block";
      if (duration) {
        setTimeout(() => {
          element.style.display = "none";
        }, duration);
      }
    }
  }

  // --- (NUEVO) Cargar Estadísticas Globales ---
  async function loadGlobalStats() {
    try {
      // 1. Llamar al endpoint que ya creaste en routes.go
      const response = await fetch("/stats/global", {
        headers: { Authorization: `Bearer ${token}` },
      });

      if (!response.ok) {
        const errorData = await response.json();
        throw new Error(errorData.error || "Error al cargar las estadísticas");
      }

      // 2. Obtener el JSON de la respuesta (ej: { total_usuarios: 5, ejercicios_populares: [...] })
      const stats = await response.json();

      // 3. Actualizar la tarjeta de "Total de Usuarios"
      if (elements.totalUsuariosEl) {
        elements.totalUsuariosEl.textContent = stats.total_usuarios;
      }

      // 4. Actualizar la lista de "Ejercicios Populares"
      if (elements.ejerciciosPopularesEl) {
        elements.ejerciciosPopularesEl.innerHTML = ""; // Limpiar el spinner "Cargando..."

        if (
          stats.ejercicios_populares &&
          stats.ejercicios_populares.length > 0
        ) {
          stats.ejercicios_populares.forEach((ejercicio) => {
            const li = document.createElement("li");
            li.className = "list-group-item";
            li.textContent = ejercicio;
            elements.ejerciciosPopularesEl.appendChild(li);
          });
        } else {
          elements.ejerciciosPopularesEl.innerHTML =
            '<li class="list-group-item text-muted">No hay datos de ejercicios.</li>';
        }
      }
    } catch (error) {
      console.error("Error fetching global stats:", error);
      showNotification(elements.adminNotification, error.message);

      // Ocultar spinners si hay error
      if (elements.totalUsuariosEl)
        elements.totalUsuariosEl.textContent = "Error";
      if (elements.ejerciciosPopularesEl)
        elements.ejerciciosPopularesEl.innerHTML =
          '<li class="list-group-item text-danger">Error al cargar</li>';
    }
  }

  // --- Inicialización ---
  // Iniciar la carga de estadísticas al entrar a la página
  loadGlobalStats();
});
