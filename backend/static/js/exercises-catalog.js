// REC_Coders/backend/static/js/exercises-catalog.js

document.addEventListener('DOMContentLoaded', async () => {
    const token = localStorage.getItem('token');
    const userRole = localStorage.getItem('userRole'); 

    if (!token) return window.location.href = '/login';
    if (userRole !== 'User' && userRole !== 'Admin') return window.location.href = '/';

    const elements = {
        notification: document.getElementById('catalog-notification'),
        exerciseSearchInput: document.getElementById('exerciseSearchInput'),
        filterCategoriaBtn: document.getElementById('filterCategoriaBtn'),
        filterCategoriaMenu: document.getElementById('filterCategoriaMenu'),
        filterGrupoMuscularBtn: document.getElementById('filterGrupoMuscularBtn'),
        filterGrupoMuscularMenu: document.getElementById('filterGrupoMuscularMenu'),
        listContainer: document.getElementById('exercise-list-container'),
        loadingMsg: document.getElementById('loadingExercisesMsg'),
        noExercisesMsg: document.getElementById('no-exercises-msg'),
    };

    let allExercises = []; 

    // --- Funciones Auxiliares (COMPLETAS) ---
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

    /**
     * (NUEVO) Helper para obtener la URL de embed de YouTube.
     * Maneja links normales, "youtu.be" y "shorts".
     */
    function getYoutubeEmbedUrl(url) {
        let videoId = '';
        try {
            const urlObj = new URL(url);
            if (url.includes('youtube.com/watch')) {
                videoId = urlObj.searchParams.get('v');
            } else if (url.includes('youtu.be/')) {
                videoId = urlObj.pathname.substring(1);
            } else if (url.includes('youtube.com/shorts/')) {
                videoId = urlObj.pathname.split('/shorts/')[1];
            }
        } catch (e) {
            console.error('URL inválida:', e);
            return null;
        }
        
        if (videoId) {
            return `https://www.youtube.com/embed/${videoId}`;
        }
        return null;
    }

    /**
     * (NUEVO) Helper para renderizar un video o una imagen.
     */
    function renderMedia(url) {
        if (!url) return '';
        
        const embedUrl = getYoutubeEmbedUrl(url);
        
        // 1. Si es un video de YouTube
        if (embedUrl) {
            return `
                <div class="ratio ratio-16x9 rounded border">
                    <iframe 
                        src="${embedUrl}" 
                        title="Video de ejercicio" 
                        allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture" 
                        allowfullscreen>
                    </iframe>
                </div>
            `;
        }

        // 2. Si es una imagen
        if (/\.(jpeg|jpg|gif|png|webp)$/i.test(url)) {
            return `<img src="${url}" class="img-fluid rounded border" alt="Demo del ejercicio">`;
        }

        // 3. Fallback (si no es ninguna de las anteriores)
        return `<a href="${url}" target="_blank" rel="noopener noreferrer">Ver demo</a>`;
    }


    /**
     * Genera el HTML para una tarjeta de ejercicio.
     * (MODIFICADO para incluir descripción completa y video/imagen)
     */
    function generateExerciseCard(exercise) {
        const collapseId = `ex-details-${exercise.id}`;
        
        let difficultyColor = 'text-success'; // Principiante (1-3)
        if (exercise.nivelDificultad > 3 && exercise.nivelDificultad <= 7) {
            difficultyColor = 'text-warning'; // Intermedio (4-7)
        } else if (exercise.nivelDificultad > 7) {
            difficultyColor = 'text-danger'; // Avanzado (8-10)
        }

        const descripcion = exercise.descripcion || 'No especificada.';
        // Descripción corta para la vista previa
        const shortDescripcion = descripcion.substring(0, 100) + (descripcion.length > 100 ? '...' : '');

        // Generar el HTML del medio (video/imagen)
        const mediaHtml = renderMedia(exercise.imagenVideo);

        return `
            <div class="col-md-6 col-lg-4 mb-4">
                <div class="card h-100 shadow-sm border-0">
                    <div class="card-body">
                        <div class="d-flex justify-content-between align-items-center mb-2">
                            <h5 class="card-title mb-0">${exercise.nombre}</h5>
                            <button class="btn btn-sm btn-outline-info" type="button" data-bs-toggle="collapse" data-bs-target="#${collapseId}" title="Ver detalles">
                                <i class="bi bi-info-circle"></i>
                            </button>
                        </div>
                        
                        <div class="mb-2">
                            <span class="badge bg-primary bg-opacity-10 text-primary me-1">${exercise.categoria || 'N/A'}</span>
                            <span class="badge bg-secondary bg-opacity-10 text-secondary">${exercise.grupoMuscular || 'N/A'}</span>
                        </div>
                        
                        <p class="card-text text-muted small">${shortDescripcion}</p>
                        
                        <div class="collapse" id="${collapseId}">
                            <hr>
                            
                            <h6><i class="bi bi-body-text me-1"></i> Descripción Completa</h6>
                            <p class="small">${descripcion}</p>

                            <h6><i class="bi bi-bar-chart-fill ${difficultyColor} me-1"></i> Nivel de Dificultad</h6>
                            <p>${exercise.nivelDificultad > 0 ? `${exercise.nivelDificultad} / 10` : 'No especificado'}</p>
                            
                            <h6><i class="bi bi-card-checklist me-1"></i> Instrucciones</h6>
                            <p class="small">${exercise.instrucciones || 'No especificadas.'}</p>
                            
                            ${mediaHtml ? `
                                <h6><i class="bi bi-camera-video me-1"></i> Demo</h6>
                                ${mediaHtml}
                            ` : ''}
                        </div>
                    </div>
                </div>
            </div>
        `;
    }

    /**
     * Renderiza las tarjetas de ejercicios filtradas.
     */
    function renderExerciseList() {
        // ... (código sin cambios)
        const searchTerm = elements.exerciseSearchInput.value.toLowerCase();
        const categoria = elements.filterCategoriaBtn.dataset.value || '';
        const grupoMuscular = elements.filterGrupoMuscularBtn.dataset.value || '';

        const filteredExercises = allExercises.filter(ex => {
            const matchesSearch = ex.nombre.toLowerCase().includes(searchTerm);
            const matchesCategoria = !categoria || ex.categoria === categoria;
            const matchesGrupo = !grupoMuscular || ex.grupoMuscular === grupoMuscular;
            return matchesSearch && matchesCategoria && matchesGrupo;
        });

        elements.listContainer.innerHTML = ''; 
        
        if (elements.loadingMsg) elements.loadingMsg.style.display = 'none';

        if (filteredExercises.length === 0) {
            if (elements.noExercisesMsg) elements.noExercisesMsg.style.display = 'block';
        } else {
            if (elements.noExercisesMsg) elements.noExercisesMsg.style.display = 'none';
            filteredExercises.forEach(ex => {
                elements.listContainer.insertAdjacentHTML('beforeend', generateExerciseCard(ex));
            });
        }
    }

    /**
     * Carga todos los ejercicios desde la API.
     */
    async function loadAllExercises() {
        // ... (código sin cambios)
        try {
            const response = await fetch('/exercises', {
                headers: { 'Authorization': `Bearer ${token}` }
            });

            if (!response.ok) throw new Error('Error al cargar la lista de ejercicios.');
            
            allExercises = await response.json() || [];
            
            const categorias = new Set(allExercises.map(e => e.categoria).filter(Boolean));
            const grupos = new Set(allExercises.map(e => e.grupoMuscular).filter(Boolean));
            
            elements.filterCategoriaMenu.innerHTML = '<li><a class="dropdown-item" href="#" data-value="">Todas las Categorías</a></li>';
            elements.filterGrupoMuscularMenu.innerHTML = '<li><a class="dropdown-item" href="#" data-value="">Todos los Grupos</a></li>';

            categorias.forEach(c => {
                elements.filterCategoriaMenu.insertAdjacentHTML('beforeend', 
                    `<li><a class="dropdown-item" href="#" data-value="${c}">${c}</a></li>`
                );
            });
            grupos.forEach(g => {
                elements.filterGrupoMuscularMenu.insertAdjacentHTML('beforeend', 
                    `<li><a class="dropdown-item" href="#" data-value="${g}">${g}</a></li>`
                );
            });

            renderExerciseList();

        } catch (error) {
            console.error('Error fetching all exercises:', error);
            if (elements.loadingMsg) elements.loadingMsg.style.display = 'none';
            showNotification(elements.notification, error.message, 'danger');
        }
    }

    // --- Inicialización y Listeners ---

    await loadAllExercises();

    elements.exerciseSearchInput.addEventListener('input', renderExerciseList);
    
    function setupDropdownListener(menuElement, buttonElement) {
        // ... (código sin cambios)
        menuElement.addEventListener('click', (e) => {
            if (e.target.classList.contains('dropdown-item')) {
                e.preventDefault();
                const value = e.target.dataset.value;
                const text = e.target.textContent;
                
                buttonElement.textContent = text;
                buttonElement.dataset.value = value;
                
                renderExerciseList();
            }
        });
    }

    setupDropdownListener(elements.filterCategoriaMenu, elements.filterCategoriaBtn);
    setupDropdownListener(elements.filterGrupoMuscularMenu, elements.filterGrupoMuscularBtn);
});