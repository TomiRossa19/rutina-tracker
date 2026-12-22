// REC_CODERS/backend/static/js/user-progress.js

document.addEventListener('DOMContentLoaded', async () => {
    const token = localStorage.getItem('token');
    const userRole = localStorage.getItem('userRole'); 

    // --- 🛡️ GUARDIA DE SEGURIDAD ---
    if (!token) return window.location.href = '/login';
    if (userRole === 'Admin') return window.location.href = '/admin';
    // --- FIN DE LA GUARDIA ---

    const elements = {
        statsContainer: document.getElementById('statsContainer'),
        notification: document.getElementById('progress-notification'),
        loadingMsg: document.getElementById('loadingProgressMsg'),
        
        frecuenciaSemanal: document.getElementById('frecuenciaSemanal'),
        rutinasPopularesList: document.getElementById('rutinasPopularesList'),
        
        historyCard: document.getElementById('history-card'),
        workoutsHistoryContainer: document.getElementById('workoutsHistoryContainer'),
        progressGraphsContainer: document.getElementById('progressGraphsContainer'),
        graphsPlaceholder: document.getElementById('graphs-placeholder'),
        exerciseSelect: document.getElementById('exerciseSelect'),
        chartCanvas: document.getElementById('progressChart'),

        paginationControls: document.getElementById('pagination-controls'),
        itemsPerPageSelect: document.getElementById('itemsPerPageSelect'),
        currentPageInput: document.getElementById('currentPageInput'),
        totalPagesSpan: document.getElementById('totalPagesSpan'),
        prevPageBtn: document.getElementById('prevPageBtn'),
        nextPageBtn: document.getElementById('nextPageBtn'),
    };

    let allWorkoutItems = [];
    let currentPage = 1;
    let itemsPerPage = 50;
    
    let progressData = null;
    let currentChart = null;

    function showNotification(element, message, type = 'danger', duration = 4000) {
        if (element) {
            element.className = `alert alert-${type}`;
            element.textContent = message;
            element.style.display = 'block';
            if(duration) {
                setTimeout(() => { element.style.display = 'none'; }, duration);
            }
        }
    }
    
    function scrollToHistoryTop() {
        elements.historyCard.scrollIntoView({ behavior: 'smooth' });
    }

    async function loadProgressData() {
        if (elements.loadingMsg) elements.loadingMsg.style.display = 'block';
        
        try {
            const [statsRes, workoutsRes] = await Promise.all([
                fetch('/user/stats', { headers: { 'Authorization': `Bearer ${token}` } }),
                fetch('/user/workouts/mine', { headers: { 'Authorization': `Bearer ${token}` } })
            ]);

            if (!statsRes.ok && statsRes.status !== 404) throw new Error('Error al cargar las estadísticas.');
            if (!workoutsRes.ok && workoutsRes.status !== 404) throw new Error('Error al cargar el historial.');

            const stats = statsRes.status === 200 ? await statsRes.json() : {};
            const workouts = workoutsRes.status === 200 ? await workoutsRes.json() : [];
            
            // --- 📊 Renderizar Estadísticas (Sin cambios) ---
            elements.frecuenciaSemanal.textContent = stats.frecuencia_por_semana ? stats.frecuencia_por_semana.toFixed(2) : '0.0';
            if (stats.rutinas_populares && stats.rutinas_populares.length > 0) {
                elements.rutinasPopularesList.innerHTML = stats.rutinas_populares
                    .map(r => `<li><i class="bi bi-star-fill text-warning me-1"></i>${r}</li>`)
                    .join('');
            } else {
                 elements.rutinasPopularesList.innerHTML = '<li><small class="text-muted">Aún no hay suficientes datos.</small></li>';
            }

            // --- 📜 Procesar Historial de Workouts (Sin cambios) ---
            if (workouts && workouts.length > 0) {
                let flatList = [];
                workouts.forEach(workout => {
                    if (workout.rutinas_realizadas && workout.rutinas_realizadas.length > 0) {
                        flatList = flatList.concat(workout.rutinas_realizadas);
                    }
                });
                flatList.sort((a, b) => new Date(b.fecha_realizacion) - new Date(a.fecha_realizacion));
                allWorkoutItems = flatList;
                itemsPerPage = parseInt(elements.itemsPerPageSelect.value);
                currentPage = 1;
                renderWorkoutsHistory();
                elements.paginationControls.style.display = 'flex';
            } else {
                 elements.workoutsHistoryContainer.innerHTML = '<p class="text-muted text-center">No hay entrenamientos registrados.</p>';
            }
            
            // --- 📈 Procesar Progreso de Ejercicios (Sin cambios) ---
            if (stats.progreso_ejercicios && Object.keys(stats.progreso_ejercicios).length > 0) {
                elements.graphsPlaceholder.style.display = 'none';
                elements.exerciseSelect.style.display = 'block';
                progressData = stats.progreso_ejercicios;
                Object.keys(progressData).forEach(exerciseName => {
                    elements.exerciseSelect.add(new Option(exerciseName, exerciseName));
                });
                renderProgressChart(Object.keys(progressData)[0]);
            } else {
                 elements.graphsPlaceholder.textContent = 'Aún no hay datos de progreso de peso para mostrar.';
            }

        } catch (error) {
            console.error('Error cargando progreso:', error);
            showNotification(elements.notification, error.message);
        } finally {
            if (elements.loadingMsg) elements.loadingMsg.style.display = 'none';
        }
    }

    /**
     * (MODIFICADO) Renderiza la porción paginada del historial.
     * Ahora apila el contenido verticalmente para mejor responsividad.
     */
    function renderWorkoutsHistory() {
        if (allWorkoutItems.length === 0) {
             elements.workoutsHistoryContainer.innerHTML = '<p class="text-muted text-center">No hay entrenamientos registrados.</p>';
             return;
        }

        const startIndex = (currentPage - 1) * itemsPerPage;
        const endIndex = startIndex + itemsPerPage;
        const paginatedItems = allWorkoutItems.slice(startIndex, endIndex);
        
        let historyHTML = '';
        
        const optionsDesktop = {
            year: 'numeric', month: 'short', day: 'numeric',
            hour: '2-digit', minute: '2-digit'
        };
        const optionsMobile = {
            year: '2-digit', month: '2-digit', day: '2-digit',
            hour: '2-digit', minute: '2-digit', hour12: false
        };

        const isMobile = window.innerWidth < 768;
        const dateOptions = isMobile ? optionsMobile : optionsDesktop;

        paginatedItems.forEach(item => {
            const date = new Date(item.fecha_realizacion).toLocaleString('es-AR', dateOptions);
            
            // --- ESTRUCTURA HTML MODIFICADA ---
            // Apila el nombre/badge y la fecha verticalmente.
            historyHTML += `
                <div class="border-bottom py-2">
                    <div class="d-flex justify-content-between align-items-center flex-wrap">
                        <strong class="me-2">${item.nombre_rutina}</strong>
                        <span class="badge bg-success ms-auto">Completada</span>
                    </div>
                    <small class="text-muted" style="font-size: 0.85rem;">${date}</small>
                </div>
            `;
            // --- FIN DE MODIFICACIÓN ---
        });
        
        elements.workoutsHistoryContainer.innerHTML = historyHTML;
        renderPagination();
    }

    /**
     * Dibuja y actualiza los controles de paginación.
     */
    function renderPagination() {
        const totalPages = Math.ceil(allWorkoutItems.length / itemsPerPage);
        
        elements.totalPagesSpan.textContent = totalPages > 0 ? totalPages : 1;
        elements.currentPageInput.value = currentPage;
        elements.currentPageInput.max = totalPages > 0 ? totalPages : 1;

        if (currentPage === 1) {
            elements.prevPageBtn.classList.add('disabled');
        } else {
            elements.prevPageBtn.classList.remove('disabled');
        }
        
        if (currentPage === totalPages || totalPages === 0) {
            elements.nextPageBtn.classList.add('disabled');
        } else {
            elements.nextPageBtn.classList.remove('disabled');
        }
    }

    /**
     * (MODIFICADO) Dibuja o actualiza el gráfico de progreso.
     * Añade ticks responsivos para el eje X.
     */
    function renderProgressChart(exerciseName) {
        if (!progressData || !progressData[exerciseName]) return;

        const data = progressData[exerciseName];
        
        const labels = data.map(d => new Date(d.fecha).toLocaleDateString('es-AR'));
        const weights = data.map(d => d.peso);

        const chartData = {
            labels: labels,
            datasets: [{
                label: `Peso (kg) para ${exerciseName}`,
                data: weights,
                fill: false,
                borderColor: 'rgb(0, 123, 255)',
                backgroundColor: 'rgba(0, 123, 255, 0.5)',
                tension: 0.1,
                pointRadius: 5,
                pointHoverRadius: 8,
            }]
        };
        
        if (currentChart) {
            currentChart.destroy();
        }

        const ctx = elements.chartCanvas.getContext('2d');
        currentChart = new Chart(ctx, {
            type: 'line',
            data: chartData,
            options: {
                responsive: true,
                maintainAspectRatio: false, // Mantiene la altura (definida en el HTML)
                scales: {
                    y: {
                        beginAtZero: false,
                        title: { display: true, text: 'Peso (kg)' }
                    },
                    x: {
                        title: { display: true, text: 'Fecha' },
                        // --- LÍNEAS AÑADIDAS (Gráfico) ---
                        ticks: {
                            autoSkip: true, // Oculta algunas etiquetas si se superponen
                            maxRotation: 0, // Mantiene las etiquetas horizontales
                            font: { size: 10 } // Reduce la fuente en móvil
                        }
                        // --- FIN DE LÍNEAS AÑADIDAS ---
                    }
                },
                plugins: {
                    tooltip: {
                        callbacks: {
                            label: function(context) {
                                return `${context.dataset.label}: ${context.parsed.y} kg`;
                            }
                        }
                    }
                }
            }
        });
    }
    
    // --- Listeners de Paginación (sin cambios) ---
    elements.itemsPerPageSelect.addEventListener('change', () => {
        itemsPerPage = parseInt(elements.itemsPerPageSelect.value);
        currentPage = 1;
        renderWorkoutsHistory();
        scrollToHistoryTop();
    });
    elements.prevPageBtn.addEventListener('click', (e) => {
        e.preventDefault();
        if (currentPage > 1) {
            currentPage--;
            renderWorkoutsHistory();
            scrollToHistoryTop();
        }
    });
    elements.nextPageBtn.addEventListener('click', (e) => {
        e.preventDefault();
        const totalPages = Math.ceil(allWorkoutItems.length / itemsPerPage);
        if (currentPage < totalPages) {
            currentPage++;
            renderWorkoutsHistory();
            scrollToHistoryTop();
        }
    });
    elements.currentPageInput.addEventListener('change', () => {
        let newPage = parseInt(elements.currentPageInput.value);
        const totalPages = Math.ceil(allWorkoutItems.length / itemsPerPage);
        
        if (newPage < 1) newPage = 1;
        if (newPage > totalPages) newPage = totalPages;
        
        currentPage = newPage;
        renderWorkoutsHistory();
        scrollToHistoryTop();
    });

    // --- Listener de Gráfico (sin cambios) ---
    elements.exerciseSelect.addEventListener('change', () => {
        const selectedExercise = elements.exerciseSelect.value;
        renderProgressChart(selectedExercise);
    });

    // --- Inicialización ---
    loadProgressData();
});