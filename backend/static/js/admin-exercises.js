// REC_Coders/backend/static/js/admin-exercises.js
document.addEventListener("DOMContentLoaded", async () => {
  const token = localStorage.getItem("token");
  const userRole = localStorage.getItem("userRole");

  // --- 🛡️ GUARDIA DE SEGURIDAD ---
  if (!token) return (window.location.href = "/login");
  if (userRole !== "Admin") return (window.location.href = "/user");
  // --- FIN DE LA GUARDIA ---

  // --- 1. Selectores de Elementos ---
  const elements = {
    // Notificaciones
    notification: document.getElementById("admin-exercise-notification"),
    modalNotification: document.getElementById("modal-notification"),
    // Filtros y Tabla
    searchInput: document.getElementById("search-input"),
    categoriaFilter: document.getElementById("filter-categoria"),
    grupoFilter: document.getElementById("filter-grupo"),
    tableBody: document.getElementById("exercise-table-body"),
    loadingMsg: document.getElementById("loading-exercises"),
    noExercisesMsg: document.getElementById("no-exercises"),
    // Modal y Formulario
    exerciseModalEl: document.getElementById("exerciseModal"),
    exerciseModal: new bootstrap.Modal(
      document.getElementById("exerciseModal")
    ),
    exerciseModalLabel: document.getElementById("exerciseModalLabel"),
    exerciseForm: document.getElementById("exerciseForm"),
    exerciseIdInput: document.getElementById("exerciseId"),
    saveExerciseBtn: document.getElementById("saveExerciseBtn"),
  };

  let allExercises = []; // Caché de todos los ejercicios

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
  function renderTable() {
    const searchTerm = elements.searchInput.value.toLowerCase();
    const categoria = elements.categoriaFilter.value;
    const grupo = elements.grupoFilter.value;

    const filteredExercises = allExercises.filter((ex) => {
      const matchesSearch = ex.nombre.toLowerCase().includes(searchTerm);
      const matchesCategoria = !categoria || ex.categoria === categoria;
      const matchesGrupo = !grupo || ex.grupoMuscular === grupo;
      return matchesSearch && matchesCategoria && matchesGrupo;
    });

    elements.tableBody.innerHTML = ""; // Limpiar tabla

    if (filteredExercises.length === 0) {
      elements.noExercisesMsg.style.display = "block";
    } else {
      elements.noExercisesMsg.style.display = "none";
      filteredExercises.forEach((ex) => {
        const row = document.createElement("tr");
        row.innerHTML = `
<td><strong>${ex.nombre}</strong></td>
<td>${ex.categoria || "N/A"}</td>
<td>${ex.grupoMuscular || "N/A"}</td>
<td>${ex.nivelDificultad || "N/A"}</td>
<td class="text-end">
  <button class="btn btn-sm btn-outline-primary btn-edit" data-id="${ex.id}">
    <i class="bi bi-pencil me-1"></i> Editar
  </button>
  <button class="btn btn-sm btn-outline-danger btn-delete" data-id="${ex.id}">
    <i class="bi bi-trash me-1"></i> Eliminar
  </button>
</td>
`;
        elements.tableBody.appendChild(row);
      });
    }
  }

  // --- 4. Carga Inicial de Datos ---
  async function loadExercises() {
    try {
      // Este endpoint (GET /exercises) es accesible por admins
      const response = await fetch("/exercises", {
        headers: { Authorization: `Bearer ${token}` },
      });

      if (!response.ok) throw new Error("Error al cargar ejercicios.");

      allExercises = (await response.json()) || [];

      // Poblar filtros dinámicamente
      const categorias = [
        ...new Set(allExercises.map((e) => e.categoria).filter(Boolean)),
      ];
      const grupos = [
        ...new Set(allExercises.map((e) => e.grupoMuscular).filter(Boolean)),
      ];

      // --- ¡OPTIMIZADO! ---
      // Resetea los filtros para evitar duplicados al recargar
      elements.categoriaFilter.innerHTML =
        '<option value="">Todas las Categorías</option>';
      elements.grupoFilter.innerHTML =
        '<option value="">Todos los Grupos</option>';

      categorias.forEach((c) => elements.categoriaFilter.add(new Option(c, c)));
      grupos.forEach((g) => elements.grupoFilter.add(new Option(g, g)));

      renderTable(); // Renderizar la tabla con los datos
      elements.loadingMsg.style.display = "none";
    } catch (error) {
      console.error(error);
      elements.loadingMsg.style.display = "none";
      showNotification(elements.notification, error.message);
    }
  }

  // --- 5. Funciones CRUD ---

  // (CREATE / UPDATE) Manejar el envío del formulario
  async function handleFormSubmit(event) {
    event.preventDefault();
    elements.saveExerciseBtn.disabled = true;
    elements.saveExerciseBtn.textContent = "Guardando...";

    const exerciseId = elements.exerciseIdInput.value;
    const isEditing = !!exerciseId;

    // Estos endpoints (POST y PUT) ya existen en tu routes.go
    const url = isEditing
      ? `/admin/exercises/${exerciseId}`
      : "/admin/exercises";
    const method = isEditing ? "PUT" : "POST";

    const formData = new FormData(elements.exerciseForm);
    const data = {
      nombre: formData.get("nombre"),
      descripcion: formData.get("descripcion"),
      categoria: formData.get("categoria"),
      grupoMuscular: formData.get("grupoMuscular"),
      nivelDificultad: parseInt(formData.get("nivelDificultad")) || 5,
      imagenVideo: formData.get("imagenVideo"),
      instrucciones: formData.get("instrucciones"),
    };

    try {
      const response = await fetch(url, {
        method: method,
        headers: {
          Authorization: `Bearer ${token}`,
          "Content-Type": "application/json",
        },
        body: JSON.stringify(data),
      });

      const result = await response.json();

      if (!response.ok) {
        throw new Error(
          result.error ||
            `Error al ${isEditing ? "actualizar" : "crear"} el ejercicio.`
        );
      }

      // Éxito
      elements.exerciseModal.hide();
      showNotification(
        elements.notification,
        `Ejercicio ${isEditing ? "actualizado" : "creado"} con éxito.`,
        "success"
      );
      await loadExercises(); // Recargar la tabla
    } catch (error) {
      console.error(error);
      showNotification(elements.modalNotification, error.message);
    } finally {
      elements.saveExerciseBtn.disabled = false;
      elements.saveExerciseBtn.textContent = "Guardar Ejercicio";
    }
  }

  // (READ for UPDATE) Manejar clic en "Editar"
  async function handleEditClick(id) {
    elements.exerciseModalLabel.textContent = "Editar Ejercicio";

    try {
      // Este endpoint (GET /admin/exercises/:id) ya existe
      const response = await fetch(`/admin/exercises/${id}`, {
        headers: { Authorization: `Bearer ${token}` },
      });
      if (!response.ok) throw new Error("No se pudo cargar el ejercicio.");

      const ex = await response.json();

      // Rellenar el formulario
      elements.exerciseIdInput.value = ex.id;
      elements.exerciseForm.nombre.value = ex.nombre;
      elements.exerciseForm.descripcion.value = ex.descripcion;
      elements.exerciseForm.categoria.value = ex.categoria;
      elements.exerciseForm.grupoMuscular.value = ex.grupoMuscular;
      elements.exerciseForm.nivelDificultad.value = ex.nivelDificultad;
      elements.exerciseForm.imagenVideo.value = ex.imagenVideo;
      elements.exerciseForm.instrucciones.value = ex.instrucciones;

      elements.exerciseModal.show();
    } catch (error) {
      console.error(error);
      showNotification(elements.notification, error.message);
    }
  }

  // (DELETE) Manejar clic en "Eliminar"
  async function handleDeleteClick(id) {
    if (
      !confirm(
        "¿Estás seguro de que querés eliminar este ejercicio? Esta acción no se puede deshacer."
      )
    ) {
      return;
    }

    try {
      // Este endpoint (DELETE /admin/exercises/:id) ya existe
      const response = await fetch(`/admin/exercises/${id}`, {
        method: "DELETE",
        headers: { Authorization: `Bearer ${token}` },
      });

      if (!response.ok) {
        const result = await response.json();
        throw new Error(result.error || "Error al eliminar el ejercicio.");
      }

      showNotification(
        elements.notification,
        "Ejercicio eliminado correctamente.",
        "success"
      );
      await loadExercises(); // Recargar la tabla
    } catch (error) {
      console.error(error);
      showNotification(elements.notification, error.message);
    }
  }

  // Limpiar el modal al cerrarse
  function resetModal() {
    elements.exerciseModalLabel.textContent = "Crear Nuevo Ejercicio";
    elements.exerciseForm.reset();
    elements.exerciseIdInput.value = "";
    elements.modalNotification.style.display = "none";
  }

  // --- 6. Listeners de Eventos ---

  // Listeners de filtros
  elements.searchInput.addEventListener("input", renderTable);
  elements.categoriaFilter.addEventListener("change", renderTable);
  elements.grupoFilter.addEventListener("change", renderTable);

  // Listener del formulario
  elements.exerciseForm.addEventListener("submit", handleFormSubmit);

  // Listener de la tabla (delegación de eventos)
  elements.tableBody.addEventListener("click", (event) => {
    const editBtn = event.target.closest(".btn-edit");
    if (editBtn) {
      handleEditClick(editBtn.dataset.id);
      return;
    }

    const deleteBtn = event.target.closest(".btn-delete");
    if (deleteBtn) {
      handleDeleteClick(deleteBtn.dataset.id);
      return;
    }
  });

  // Listener para limpiar el modal
  elements.exerciseModalEl.addEventListener("hidden.bs.modal", resetModal);

  // --- 7. Carga Inicial ---
  loadExercises();
});
