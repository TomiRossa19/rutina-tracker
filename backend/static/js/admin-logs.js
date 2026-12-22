// REC_Coders/backend/static/js/admin-logs.js
document.addEventListener("DOMContentLoaded", async () => {
  const token = localStorage.getItem("token");
  const userRole = localStorage.getItem("userRole");

  // --- 🛡️ GUARDIA DE SEGURIDAD ---
  if (!token) return (window.location.href = "/login");
  if (userRole !== "Admin") return (window.location.href = "/user");

  // --- 1. Selectores de Elementos ---
  const elements = {
    notification: document.getElementById("admin-logs-notification"),
    tableBody: document.getElementById("logs-table-body"),
    loadingMsg: document.getElementById("loading-logs"),
    noLogsMsg: document.getElementById("no-logs"),
  };

  // --- 2. Funciones Helper ---
  function showNotification(el, message, type = "danger") {
    el.className = `alert alert-${type}`;
    el.textContent = message;
    el.style.display = "block";
    setTimeout(() => {
      el.style.display = "none";
    }, 4000);
  }

  /**
   * (ACTUALIZADO) Parsea el string del log de main.go
   * Formato esperado: "TIMESTAMP | STATUS | IP | METHOD RUTA | user_id: <ID> | user_email: <EMAIL>"
   */
  function parseLogMessage(message) {
    try {
      const parts = message.split(" | ");
      if (parts.length < 6) {
        // Formato viejo o inválido
        return {
          method: "N/A",
          route: message,
          userId: "N/A",
          userEmail: "N/A",
        };
      }

      // parts[0] es TIMESTAMP (lo ignoramos, usamos el del modelo)
      // parts[1] es STATUS (lo ignoramos por ahora)
      // parts[2] es CLIENT_IP (lo ignoramos por ahora)

      // Parte 3: "METHOD RUTA"
      const actionParts = parts[3].split(" ");
      const method = actionParts[0];
      const route = actionParts.slice(1).join(" "); // El resto es la ruta

      // Parte 4: "user_id: <ID>"
      const userId = parts[4].split(": ")[1] || "N/A";

      // Parte 5: "user_email: <EMAIL>"
      const userEmail = parts[5].split(": ")[1] || "N/A";

      return {
        method,
        route,
        userId: userId === "<nil>" ? "N/A" : userId, // Limpia si el usuario no estaba logueado
        userEmail: userEmail === "<nil>" ? "N/A" : userEmail, // Limpia si el usuario no estaba logueado
      };
    } catch (e) {
      console.warn("Error parseando log:", e, message);
      return { method: "N/A", route: message, userId: "N/A", userEmail: "N/A" };
    }
  }

  /**
   * (ACTUALIZADO) Renderiza una fila de la tabla de log (<tr>)
   * con el orden de columnas que pediste.
   */
  function renderLogEntry(log) {
    const tableRow = document.createElement("tr");

    // Col 1 y 2: Fecha y Hora (del modelo, para evitar duplicados)
    const logDate = new Date(log.Timestamp); //
    const fecha = logDate.toLocaleDateString("es-AR", {
      day: "2-digit",
      month: "2-digit",
      year: "numeric",
    });
    const hora = logDate.toLocaleTimeString("es-AR");

    // Parseamos el mensaje (log.Mensaje) para las otras columnas
    const details = parseLogMessage(log.Mensaje);

    // Estilos para el método (POST, PUT, etc.)
    let methodClass = "text-dark";
    if (details.method === "POST") methodClass = "text-success fw-bold";
    if (details.method === "PUT" || details.method === "PATCH")
      methodClass = "text-info fw-bold";
    if (details.method === "DELETE") methodClass = "text-danger fw-bold";

    // Columnas en el orden que pediste
    tableRow.innerHTML = `
        <td>${fecha}</td>
        <td>${hora}</td>
        <td>${details.userEmail}</td>
        <td><span class="${methodClass}">${details.method}</span></td>
        <td><code>${details.route}</code></td>
        <td><small>${details.userId}</small></td>
    `;

    return tableRow;
  }

  // --- 3. Carga Inicial de Datos (Sin cambios) ---
  async function loadLogs() {
    elements.loadingMsg.style.display = "block";
    elements.noLogsMsg.style.display = "none";
    elements.tableBody.innerHTML = ""; // Limpiar tabla

    try {
      // Usamos la ruta correcta de la API
      const response = await fetch("/admin/allLogs", {
        headers: { Authorization: `Bearer ${token}` },
      });

      if (!response.ok) {
        const data = await response.json();
        throw new Error(data.error || "Error al cargar los logs.");
      }

      const logs = (await response.json()) || [];

      if (logs.length === 0) {
        elements.noLogsMsg.style.display = "block";
      } else {
        // Renderizar logs (del más nuevo al más viejo)
        logs.reverse().forEach((log) => {
          elements.tableBody.appendChild(renderLogEntry(log));
        });
      }
    } catch (error) {
      console.error(error);
      elements.tableBody.innerHTML = `<tr><td colspan="6" class="text-center text-danger">${error.message}</td></tr>`;
      showNotification(elements.notification, error.message);
    } finally {
      elements.loadingMsg.style.display = "none"; // Ocultar "cargando"
    }
  }

  // --- 4. Carga Inicial (Sin cambios) ---
  loadLogs();
});
