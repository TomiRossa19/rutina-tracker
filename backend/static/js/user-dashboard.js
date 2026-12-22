// REC_Coders/backend/static/js/user-dashboard.js (VERSIÓN FINAL)

document.addEventListener('DOMContentLoaded', async () => {
    const token = localStorage.getItem('token');
    const userRole = localStorage.getItem('userRole'); 
    
    if (!token) {
        return window.location.href = '/login';
    } else if (userRole === 'Admin') { 
        return window.location.href = '/admin';
    }

    const elements = {
        rutinasContainer: document.getElementById('rutinasContainer'),
        loadingMessage: document.getElementById('loadingMessage'),
        routineNotification: document.getElementById('routine-notification'),
        
        // --- Modal Crear/Editar Rutina ---
        createRoutineModalEl: document.getElementById('createRoutineModal'),
        createRoutineForm: document.getElementById('createRoutineForm'),
        exercisesInRoutineContainer: document.getElementById('exercisesInRoutineContainer'),
        noExercisesPlaceholder: document.getElementById('no-exercises-placeholder'),
        createRoutineNotification: document.getElementById('create-routine-notification'),
        openExerciseBrowserBtn: document.getElementById('openExerciseBrowserBtn'), 
        
        // --- Modal Explorador de Ejercicios ---
        exerciseBrowserModalEl: document.getElementById('exerciseBrowserModal'),
        exerciseSearchInput: document.getElementById('exerciseSearchInput'),
        filterCategoria: document.getElementById('filterCategoria'),
        filterGrupoMuscular: document.getElementById('filterGrupoMuscular'),
        exerciseListContainer: document.getElementById('exerciseListContainer'),
        exerciseCount: document.getElementById('exercise-count'),
        activeFiltersBadge: document.getElementById('active-filters-badge'),
        clearFiltersBtn: document.getElementById('clearFiltersBtn'),
        acceptExerciseSelectionBtn: document.getElementById('acceptExerciseSelectionBtn'),
        exerciseBrowserCloseBtn: document.getElementById('exerciseBrowserCloseBtn'),
        exerciseBrowserCancelBtn: document.getElementById('exerciseBrowserCancelBtn'),

        // --- Modal Ver Rutina ---
        viewRoutineModalEl: document.getElementById('viewRoutineModal'),
        viewRoutineContent: document.getElementById('viewRoutineContent'),
        viewRoutineNotification: document.getElementById('viewRoutineNotification'),
        deleteRoutineBtn: document.getElementById('deleteRoutineBtn'),
        editRoutineBtn: document.getElementById('editRoutineBtn'),
    };

    // Instancias de Modales
    const createRoutineModal = elements.createRoutineModalEl ? new bootstrap.Modal(elements.createRoutineModalEl) : null;
    const viewRoutineModal = elements.viewRoutineModalEl ? new bootstrap.Modal(elements.viewRoutineModalEl) : null;
    const exerciseBrowserModal = elements.exerciseBrowserModalEl ? new bootstrap.Modal(elements.exerciseBrowserModalEl) : null;

    // Estado de la aplicación
    let allExercises = [];
    let exercisesInRoutine = new Set(); 
    let tempSelectedExercises = new Set(); 
    let editingRoutineId = null;
    let routineToMarkDone = null;

    // --- Funciones Auxiliares (Sin cambios) ---
    function showNotification(element, message, type = 'danger', duration = 3000) {
        if (element) {
            element.className = `alert alert-${type}`;
            element.textContent = message;
            element.style.display = 'block';
            if(duration) {
                setTimeout(() => { element.style.display = 'none'; }, duration);
            }
        }
    }
    function hideNotification(element) {
        if (element) {
            element.style.display = 'none';
        }
    }
    function updateRoutinePlaceholder() {
        if (elements.noExercisesPlaceholder) {
            elements.noExercisesPlaceholder.style.display = exercisesInRoutine.size === 0 ? 'block' : 'none';
        }
    }


    // --- 1. Carga de Rutinas (Sin cambios) ---
    function generateRoutineCard(r) {
        // ... (código sin cambios)
        const ejercicios = r.ejercicios || [];
        const totalEjercicios = ejercicios.length;
        const totalSeries = ejercicios.reduce((sum, e) => sum + e.series, 0);

        return `
            <div class="col-12 col-md-6 col-lg-4 mb-4">
                <div class="card h-100 shadow-sm">
                    <div class="card-body">
                        <h5 class="card-title">${r.nombre || 'Rutina sin nombre'}</h5> 
                        <p class="card-text text-muted">${totalEjercicios} ejercicios | ${totalSeries} series</p>
                        <p class="card-text"><small>${r.descripcion || 'Sin descripción.'}</small></p>
                        <div class="d-flex gap-2 mt-2">
                            <button class="btn btn-sm btn-outline-primary view-btn" data-id="${r.id || r._id}">
                                <i class="bi bi-eye"></i> Ver
                            </button>
                            <button class="btn btn-sm btn-success mark-done-btn" data-id="${r.id || r._id}">
                                <i class="bi bi-check-circle"></i> Completada
                            </button>
                        </div>
                    </div>
                </div>
            </div>`;
    }
    async function loadRoutines() {
        // ... (código sin cambios)
        if (elements.loadingMessage) elements.loadingMessage.style.display = 'block';
        elements.rutinasContainer.innerHTML = ''; 
        hideNotification(elements.routineNotification);

        try {
            const res = await fetch('/user/routines/mine', { 
                headers: { 'Authorization': `Bearer ${token}` }
            });

            if (res.ok) {
                const rutinas = await res.json();
                if (rutinas.length === 0) {
                    elements.rutinasContainer.innerHTML = '<p class="text-center text-muted">Aún no tenés rutinas creadas. ¡Crea una para empezar!</p>';
                } else {
                    rutinas.forEach(r => {
                        elements.rutinasContainer.insertAdjacentHTML('beforeend', generateRoutineCard(r));
                    });
                    document.querySelectorAll('.mark-done-btn').forEach(btn => btn.addEventListener('click', markRoutineAsDone));
                    document.querySelectorAll('.view-btn').forEach(btn => btn.addEventListener('click', viewRoutine));
                }
            } else if (res.status === 404) {
                elements.rutinasContainer.innerHTML = '<p class="text-center text-muted">Aún no tenés rutinas creadas. ¡Crea una para empezar!</p>';
            } else {
                throw new Error('Error al cargar las rutinas. Por favor, intenta de nuevo.');
            }
        } catch (err) {
            console.error('Error fetching routines:', err);
            showNotification(elements.routineNotification, 'Error al cargar tus rutinas.');
        } finally {
            if (elements.loadingMessage) elements.loadingMessage.style.display = 'none';
        }
    }
    async function markRoutineAsDone(event) {
        // ... (código sin cambios)
        const button = event.currentTarget;
        const routineID = button.dataset.id;
        routineToMarkDone = routineID;
        const confirmModal = new bootstrap.Modal(document.getElementById('confirmMarkDoneModal'));
        confirmModal.show();
        const confirmButton = document.getElementById('confirmMarkDoneBtn');
        confirmButton.replaceWith(confirmButton.cloneNode(true));
        const newConfirmButton = document.getElementById('confirmMarkDoneBtn');

        newConfirmButton.addEventListener('click', async () => {
            newConfirmButton.disabled = true;
            newConfirmButton.textContent = 'Guardando...';
            try {
                const response = await fetch(`/user/workouts/${routineToMarkDone}/done`, {
                    method: 'POST',
                    headers: { 'Authorization': `Bearer ${token}` }
                });
                if (response.ok) {
                    showNotification(elements.routineNotification, '✅ ¡Rutina marcada como completada!', 'success', 4000);
                } else {
                    const result = await response.json();
                    throw new Error(result.error || 'Error al guardar el workout.');
                }
            } catch (error) {
                console.error('Error al marcar rutina como completada:', error);
                showNotification(elements.routineNotification, error.message);
            } finally {
                newConfirmButton.disabled = false;
                newConfirmButton.textContent = 'Confirmar';
                confirmModal.hide();
            }
        });
    }

    // --- 2. Ver / Editar / Eliminar Rutinas (Sin cambios) ---
    async function viewRoutine(event) {
        // ... (código sin cambios)
        const routineID = event.target.closest('button').dataset.id;
        hideNotification(viewRoutineNotification);
        viewRoutineContent.innerHTML = '<p class="text-center text-muted">Cargando rutina...</p>';
        try {
            const res = await fetch(`/user/routines/${routineID}`, {
                method: 'GET',
                headers: { 'Authorization': `Bearer ${token}` }
            });
            if (!res.ok) throw new Error('No se pudo cargar la rutina.');
            const routine = await res.json();
            const ejerciciosHTML = routine.ejercicios && routine.ejercicios.length > 0
                ? routine.ejercicios.map(e => `
                    <li class="list-group-item d-flex justify-content-between align-items-center">
                        <div>
                            <strong>${e.nombre}</strong><br>
                            <small>${e.series} series | ${e.repeticiones} rep | ${e.peso} kg</small>
                        </div>
                    </li>`
                ).join('')
                : '<li class="list-group-item text-muted">No hay ejercicios cargados</li>';
            viewRoutineContent.innerHTML = `
                <h5>${routine.nombre}</h5>
                <p>${routine.descripcion || 'Sin descripción.'}</p>
                <h6>Ejercicios</h6>
                <ul class="list-group mb-3">${ejerciciosHTML}</ul>
            `;
            deleteRoutineBtn.dataset.id = routine.id;
            editRoutineBtn.dataset.id = routine.id;
            viewRoutineModal.show();
        } catch (err) {
            showNotification(viewRoutineNotification, err.message);
        }
    }
    async function deleteRoutine(event) {
        // ... (código sin cambios)
        const id = event.currentTarget.dataset.id;
        if (!confirm('¿Seguro que querés eliminar esta rutina?')) return;
        try {
            const res = await fetch(`/user/routines/${id}`, {
                method: 'DELETE',
                headers: { 'Authorization': `Bearer ${token}` }
            });
            if (!res.ok) throw new Error('No se pudo eliminar la rutina.');
            showNotification(elements.routineNotification, 'Rutina eliminada correctamente.', 'success', 3000);
            viewRoutineModal.hide();
            loadRoutines();
        } catch (err) {
            showNotification(viewRoutineNotification, err.message);
        }
    }
    async function editRoutine(event) {
        // ... (código sin cambios)
        const id = event.currentTarget.dataset.id;
        hideNotification(viewRoutineNotification);

        try {
            const res = await fetch(`/user/routines/${id}`, {
                headers: { 'Authorization': `Bearer ${token}` }
            });

            if (!res.ok) throw new Error('No se pudo cargar la rutina.');
            const routine = await res.json();

            viewRoutineModal.hide();
            editingRoutineId = routine.id;
            document.querySelector('#createRoutineModalLabel').textContent = 'Editar Rutina';
            createRoutineModal.show();

            document.getElementById('routineName').value = routine.nombre;
            document.getElementById('routineDescription').value = routine.descripcion;

            elements.exercisesInRoutineContainer.innerHTML = '';
            exercisesInRoutine.clear();

            routine.ejercicios.forEach(e => {
                const fullExercise = allExercises.find(ex => ex.id === e.idEjercicio);
                if (fullExercise) {
                    addExerciseFieldToRoutine(fullExercise, e); 
                    exercisesInRoutine.add(fullExercise.id);
                }
            });
            updateRoutinePlaceholder();

        } catch (err) {
            showNotification(viewRoutineNotification, err.message);
        }
    }
    if (deleteRoutineBtn) deleteRoutineBtn.addEventListener('click', deleteRoutine);
    if (editRoutineBtn) editRoutineBtn.addEventListener('click', editRoutine);


    // --- 3. Creación de Rutinas (Lógica MODIFICADA) ---
    async function fetchAllExercises() {
        // ... (código sin cambios)
        try {
            const response = await fetch('/exercises', {
                headers: { 'Authorization': `Bearer ${token}` }
            });
            if (!response.ok) throw new Error('Error de red');
            
            allExercises = await response.json() || [];
            
            const categorias = new Set(allExercises.map(e => e.categoria).filter(Boolean));
            const grupos = new Set(allExercises.map(e => e.grupoMuscular).filter(Boolean));
            
            elements.filterCategoria.innerHTML = '<option value="">Todas</option>';
            categorias.forEach(c => elements.filterCategoria.add(new Option(c, c)));
            
            elements.filterGrupoMuscular.innerHTML = '<option value="">Todos</option>';
            grupos.forEach(g => elements.filterGrupoMuscular.add(new Option(g, g)));

        } catch (error) {
            console.error('Error fetching all exercises:', error);
            showNotification(elements.createRoutineNotification, 'No se pudo cargar la lista de ejercicios disponibles.', 'warning', 5000);
        }
    }
    function renderExerciseList() {
        // ... (código sin cambios)
        const searchTerm = elements.exerciseSearchInput.value.toLowerCase();
        const categoria = elements.filterCategoria.value;
        const grupoMuscular = elements.filterGrupoMuscular.value;

        const filtersActive = categoria || grupoMuscular;
        elements.activeFiltersBadge.style.display = filtersActive ? 'inline-block' : 'none';

        let filteredExercises = allExercises.filter(ex => {
            const matchesSearch = ex.nombre.toLowerCase().includes(searchTerm);
            const matchesCategoria = !categoria || ex.categoria === categoria;
            const matchesGrupo = !grupoMuscular || ex.grupoMuscular === grupoMuscular;
            return matchesSearch && matchesCategoria && matchesGrupo;
        });

        elements.exerciseCount.textContent = `${filteredExercises.length} ejercicios encontrados`;
        elements.exerciseListContainer.innerHTML = '';

        if (filteredExercises.length === 0) {
            elements.exerciseListContainer.innerHTML = '<p class="text-center text-muted">No se encontraron ejercicios con esos filtros.</p>';
            return;
        }

        filteredExercises.forEach(ex => {
            const isAdded = tempSelectedExercises.has(ex.id);
            const collapseId = `ex-details-${ex.id}`;

            const cardHTML = `
                <div class="card mb-2">
                    <div class="card-body p-2">
                        <div class="d-flex justify-content-between align-items-center">
                            <div>
                                <strong class="me-2">${ex.nombre}</strong>
                                <small class="text-muted">${ex.grupoMuscular}</small>
                            </div>
                            <div>
                                <button class="btn btn-sm btn-outline-info me-1" type="button" data-bs-toggle="collapse" data-bs-target="#${collapseId}">
                                    <i class="bi bi-info-circle"></i>
                                </button>
                                <button class="btn btn-sm ${isAdded ? 'btn-success' : 'btn-primary'} select-exercise-btn" data-id="${ex.id}">
                                    ${isAdded 
                                        ? '<i class="bi bi-check-lg"></i><span> Agregado</span>' 
                                        : '<i class="bi bi-plus"></i><span> Seleccionar</span>'} 
                                </button>
                            </div>
                        </div>
                        <div class="collapse mt-2" id="${collapseId}">
                            <div class="border-top pt-2">
                                <p><strong>Categoría:</strong> ${ex.categoria}</p>
                                <p><strong>Dificultad:</strong> Nivel ${ex.nivelDificultad}</p>
                                <p><strong>Descripción:</strong> ${ex.descripcion || 'N/A'}</p>
                                <p><strong>Instrucciones:</strong> ${ex.instrucciones || 'N/A'}</p>
                            </div>
                        </div>
                    </div>
                </div>
            `;
            elements.exerciseListContainer.insertAdjacentHTML('beforeend', cardHTML);
        });
    }
    function addExerciseFieldToRoutine(exercise, defaults = { series: 3, repeticiones: 10, peso: 0 }) {
        // ... (código sin cambios)
        updateRoutinePlaceholder(); 

        const fieldId = `routine-exercise-${exercise.id}`;
        
        if (document.getElementById(fieldId)) return;

        const exerciseField = document.createElement('div');
        exerciseField.className = 'card card-body bg-light mb-3';
        exerciseField.id = fieldId;
        exerciseField.dataset.exerciseId = exercise.id; 

        exerciseField.innerHTML = `
            <div class="d-flex justify-content-between align-items-center mb-2">
                <h6 class="mb-0 text-primary">${exercise.nombre}</h6>
                <button type="button" class="btn btn-sm btn-outline-danger remove-exercise-btn" data-id="${exercise.id}" data-target-id="${fieldId}">
                    <i class="bi bi-x-lg"></i>
                </button>
            </div>
            <p class="small text-muted">${exercise.descripcion || 'Sin descripción.'}</p>
            <div class="row">
                <div class="col-md-4 mb-2">
                    <label class="form-label small">Series</label>
                    <input type="number" class="form-control" name="series" value="${defaults.series}" min="1" required>
                </div>
                <div class="col-md-4 mb-2">
                    <label class="form-label small">Repeticiones</label>
                    <input type="number" class="form-control" name="repeticiones" value="${defaults.repeticiones}" min="1" required>
                </div>
                <div class="col-md-4 mb-2">
                    <label class="form-label small">Peso (kg)</label>
                    <input type="number" class="form-control" name="peso" value="${defaults.peso}" min="0" required>
                </div>
            </div>
        `;

        elements.exercisesInRoutineContainer.appendChild(exerciseField);
        
        exerciseField.querySelector('.remove-exercise-btn').addEventListener('click', (e) => {
            const idToRemove = e.currentTarget.dataset.id;
            const targetId = e.currentTarget.dataset.targetId;
            document.getElementById(targetId).remove();
            exercisesInRoutine.delete(idToRemove); 
            updateRoutinePlaceholder();
        });
    }
    function removeExerciseFieldFromRoutine(exerciseId) {
        // ... (código sin cambios)
        const fieldId = `routine-exercise-${exerciseId}`;
        const exerciseField = document.getElementById(fieldId);
        if (exerciseField) {
            exerciseField.remove();
        }
    }

    // --- Listeners del Explorador de Ejercicios (MODIFICADOS) ---
    
    /**
     * (MODIFICADO) Al abrir el explorador:
     * 1. Limpia el buscador y los filtros.
     * 2. Clona el Set "real" (exercisesInRoutine) al Set "temporal" (tempSelectedExercises).
     * 3. Renderiza la lista.
     */
    elements.exerciseBrowserModalEl.addEventListener('show.bs.modal', () => {
        // --- ¡CORREGIDO! Limpiar el buscador y filtros CADA VEZ que se abre ---
        elements.exerciseSearchInput.value = ""; 
        elements.filterCategoria.value = "";
        elements.filterGrupoMuscular.value = "";
        // --- Fin de la corrección ---

        tempSelectedExercises = new Set(exercisesInRoutine);
        renderExerciseList();
    });
    
    // Listeners de búsqueda y filtros (sin cambios)
    elements.exerciseSearchInput.addEventListener('input', renderExerciseList);
    elements.filterCategoria.addEventListener('change', renderExerciseList);
    elements.filterGrupoMuscular.addEventListener('change', renderExerciseList);
    elements.clearFiltersBtn.addEventListener('click', (e) => {
        e.preventDefault();
        elements.filterCategoria.value = '';
        elements.filterGrupoMuscular.value = '';
        renderExerciseList();
    });

    elements.exerciseListContainer.addEventListener('click', (e) => {
        // ... (código sin cambios)
        const button = e.target.closest('.select-exercise-btn');
        if (button) {
            const exerciseId = button.dataset.id;
            
            if (tempSelectedExercises.has(exerciseId)) {
                tempSelectedExercises.delete(exerciseId);
                button.innerHTML = '<i class="bi bi-plus"></i><span> Seleccionar</span>';
                button.classList.remove('btn-success');
                button.classList.add('btn-primary');
            } else {
                tempSelectedExercises.add(exerciseId);
                button.innerHTML = '<i class="bi bi-check-lg"></i><span> Agregado</span>';
                button.classList.remove('btn-primary');
                button.classList.add('btn-success');
            }
        }
    });

    /**
     * (MODIFICADO) Listener para el botón "Aceptar".
     * Ya no limpia el input (se hace al abrir).
     */
    elements.acceptExerciseSelectionBtn.addEventListener('click', () => {
        // 1. Sincronizar temp -> real (Añadir)
        tempSelectedExercises.forEach(id => {
            if (!exercisesInRoutine.has(id)) {
                const exercise = allExercises.find(ex => ex.id === id);
                if (exercise) {
                    addExerciseFieldToRoutine(exercise);
                    exercisesInRoutine.add(id); 
                }
            }
        });

        // 2. Sincronizar temp -> real (Quitar)
        exercisesInRoutine.forEach(id => {
            if (!tempSelectedExercises.has(id)) {
                removeExerciseFieldFromRoutine(id);
                exercisesInRoutine.delete(id); 
            }
        });

        updateRoutinePlaceholder();
        
        // 3. Manejo manual de modales
        exerciseBrowserModal.hide();
        createRoutineModal.show(); // Vuelve a mostrar el Modal 1
    });

    /**
     * (MODIFICADO) Listeners para "Cancelar" y "X"
     * Ya no limpian el input (se hace al abrir).
     */
    function cancelExerciseSelection() {
        exerciseBrowserModal.hide();
        createRoutineModal.show();
    }
    elements.exerciseBrowserCancelBtn.addEventListener('click', cancelExerciseSelection);
    elements.exerciseBrowserCloseBtn.addEventListener('click', cancelExerciseSelection);


    // --- Listeners del Modal de Creación/Edición (Sin cambios) ---
    elements.createRoutineModalEl.addEventListener('hidden.bs.modal', (event) => {
        // ... (código sin cambios)
        if (event.target.id === 'createRoutineModal' && document.getElementById('exerciseBrowserModal').classList.contains('show')) {
            event.stopPropagation();
            return;
        }
        editingRoutineId = null;
        document.querySelector('#createRoutineModalLabel').textContent = 'Crear Nueva Rutina';
        elements.createRoutineForm.reset();
        elements.exercisesInRoutineContainer.innerHTML = '';
        exercisesInRoutine.clear();
        tempSelectedExercises.clear(); 
        updateRoutinePlaceholder();
    });

    if (elements.createRoutineForm) {
        elements.createRoutineForm.addEventListener('submit', async function(event) {
            // ... (código sin cambios)
            event.preventDefault();
            hideNotification(elements.createRoutineNotification);
            
            const submitButton = event.submitter;
            submitButton.disabled = true;
            submitButton.textContent = 'Guardando...';

            const exercises = [];
            const exerciseCards = elements.exercisesInRoutineContainer.querySelectorAll('.card');
            
            exerciseCards.forEach(card => {
                const exerciseId = card.dataset.exerciseId;
                const exerciseName = card.querySelector('h6').textContent; 
                
                exercises.push({
                    IDEjercicio: exerciseId,
                    Nombre: exerciseName,
                    Series: parseInt(card.querySelector('input[name="series"]').value),
                    Repeticiones: parseInt(card.querySelector('input[name="repeticiones"]').value),
                    Peso: parseInt(card.querySelector('input[name="peso"]').value)
                });
            });

            if (exercises.length === 0) {
                showNotification(elements.createRoutineNotification, 'Debes añadir al menos un ejercicio a la rutina.');
                submitButton.disabled = false;
                submitButton.textContent = 'Guardar Rutina';
                return;
            }

            const payload = {
                nombre: document.getElementById('routineName').value,
                descripcion: document.getElementById('routineDescription').value,
                ejercicios: exercises
            };
            
            try {
                const url = editingRoutineId ? `/user/routines/${editingRoutineId}` : '/user/routines';
                const method = editingRoutineId ? 'PUT' : 'POST';

                const response = await fetch(url, {
                    method,
                    headers: { 'Authorization': `Bearer ${token}`, 'Content-Type': 'application/json' },
                    body: JSON.stringify(payload)
                });

                const result = await response.json();

                if (response.ok) {
                    const message = editingRoutineId ? '¡Rutina actualizada exitosamente!' : '¡Rutina creada exitosamente!';
                    showNotification(elements.routineNotification, message, 'success', 3000);
                    
                    createRoutineModal.hide(); 
                    loadRoutines(); 
                } else {
                    throw new Error(result.error || 'Error al guardar la rutina.');
                }
            } catch (error) {
                showNotification(elements.createRoutineNotification, error.message);
                console.error('Error saving routine:', error);
            } finally {
                submitButton.disabled = false;
                submitButton.textContent = 'Guardar Rutina';
            }
        });
    }

    // --- Inicialización ---
    await fetchAllExercises(); 
    loadRoutines(); 
    updateRoutinePlaceholder(); 
});