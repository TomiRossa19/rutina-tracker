// REC_Coders/backend/static/js/admin-users.js
document.addEventListener("DOMContentLoaded", async () => {
  const token = localStorage.getItem("token");
  const userRole = localStorage.getItem("userRole");

  // --- 🛡️ GUARDIA DE SEGURIDAD ---
  if (!token) return (window.location.href = "/login");
  if (userRole !== "Admin") return (window.location.href = "/user");

  // --- 1. Selectores de Elementos ---
  const elements = {
    notification: document.getElementById("admin-user-notification"),
    searchInput: document.getElementById("search-user-input"),
    tableBody: document.getElementById("user-table-body"),
    loadingMsg: document.getElementById("loading-users"),
    noUsersMsg: document.getElementById("no-users"),
  };

  let allUsers = []; // Caché de usuarios

  // --- 2. Funciones Helper ---
  function showNotification(el, message, type = "danger") {
    el.className = `alert alert-${type}`;
    el.textContent = message;
    el.style.display = "block";
    setTimeout(() => {
      el.style.display = "none";
    }, 4000);
  }

  // --- 3. Renderizado de la Tabla ---
  function renderUserTable() {
    const searchTerm = elements.searchInput.value.toLowerCase();

    const filteredUsers = allUsers.filter((user) => {
      return (
        user.nombre_usuario.toLowerCase().includes(searchTerm) ||
        user.email.toLowerCase().includes(searchTerm)
      );
    });

    elements.tableBody.innerHTML = ""; // Limpiar tabla

    if (filteredUsers.length === 0) {
      elements.noUsersMsg.style.display = "block";
    } else {
      elements.noUsersMsg.style.display = "none";
      filteredUsers.forEach((user) => {
        const row = document.createElement("tr");

        // Esta lógica ya maneja que el rol no venga en el DTO (como está actualmente)
        // user.rol será 'undefined', por lo que userRol será "N/A"
        const userRol = user.rol
          ? user.rol === "Admin"
            ? '<span class="badge bg-danger">Admin</span>'
            : '<span class="badge bg-secondary">User</span>'
          : '<span class="badge bg-light text-dark">N/A</span>'; // <-- Muestra N/A si el DTO no trae el rol

        row.innerHTML = `
                    <td>${user.nombre_usuario}</td>
                    <td>${user.email}</td>
                    <td>${userRol}</td> 
                    <td>${user.objetivo || "N/A"}</td>
                    <td>${user.nivel_experiencia || "N/A"}</td>
                `;
        elements.tableBody.appendChild(row);
      });
    }
  }

  // --- 4. Carga Inicial de Datos ---
  async function loadUsers() {
    try {
      // --- ¡CORREGIDO! ---
      // Llamamos a la ruta que SÍ existe en routes.go
      const response = await fetch("/admin/allUsers", {
        headers: { Authorization: `Bearer ${token}` },
      });

      if (!response.ok) {
        const data = await response.json();
        throw new Error(data.error || "Error al cargar usuarios.");
      }

      allUsers = (await response.json()) || [];

      renderUserTable();
      elements.loadingMsg.style.display = "none";
    } catch (error) {
      console.error(error);
      elements.loadingMsg.style.display = "none";
      // --- ¡CORREGIDO! ---
      // Mensaje de error genérico
      showNotification(elements.notification, error.message);
    }
  }

  // --- 5. Listeners ---
  elements.searchInput.addEventListener("input", renderUserTable);

  // --- 6. Carga Inicial ---
  loadUsers();
});
