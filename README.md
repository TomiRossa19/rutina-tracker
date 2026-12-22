# 👨‍💻 REC_Coders

Aplicación web de entrenamiento hecha en **Go (Gin) + MongoDB**. Permite consultar un catálogo de ejercicios, armar rutinas personalizadas, registrar entrenamientos y seguir el progreso. Incluye un panel de administración y autenticación con JWT.

## Funcionalidades

**Usuarios**
- Registro, inicio y cierre de sesión (JWT)
- Perfil: ver y editar datos, cambiar contraseña
- Catálogo de ejercicios con búsqueda
- Crear, editar y eliminar rutinas propias
- Marcar rutinas como realizadas y ver el historial de entrenamientos
- Estadísticas personales de progreso

**Administradores**
- ABM de ejercicios
- Listado de usuarios
- Estadísticas globales
- Registro de logs de las acciones (POST/PUT/PATCH/DELETE) con usuario e IP

## Tecnologías

- [Go](https://go.dev/) 1.24+
- [Gin](https://gin-gonic.com/): servidor HTTP y plantillas HTML
- [MongoDB](https://www.mongodb.com/) con el driver oficial de Go
- JWT (`golang-jwt/jwt`) y bcrypt (`golang.org/x/crypto`)
- HTML, CSS y JavaScript para el frontend (lo sirve el mismo servidor)

## Cómo ejecutarlo

Guía paso a paso probada en Windows 11. Los comandos van en PowerShell.

### 1. Instalar Go

Necesitás Go 1.24 o superior. Si no lo tenés:

```powershell
winget install --id GoLang.Go --exact
```

Para verificar, abrí una terminal nueva y ejecutá `go version`.

### 2. Instalar MongoDB

```powershell
winget install --id MongoDB.Server --exact
winget install --id MongoDB.Shell --exact
```

- El primero instala la base de datos. Windows te va a pedir permiso de administrador; aceptalo. Queda instalada como servicio y arranca sola cada vez que prendés la PC.
- El segundo instala `mongosh`, la consola de MongoDB. Se usa en el paso 6.

Cerrá la terminal y abrí una nueva para que se reconozcan los comandos nuevos.

Para verificar que MongoDB está corriendo:

```powershell
Get-Service MongoDB
```

Tiene que decir `Running`. Si dice `Stopped`, inicialo con `Start-Service MongoDB` desde una terminal abierta como administrador.

> **Alternativa con Docker:** en lugar de instalar MongoDB, podés ejecutar `docker run -d -p 27017:27017 --name mongo mongo`. En ese caso, la consola del paso 6 se abre con `docker exec -it mongo mongosh`.

### 3. Descargar el proyecto

```powershell
git clone <url-del-repo>
cd <nombre-del-repo>
```

### 4. Levantar el servidor

Desde la carpeta del proyecto (los comandos tienen que ejecutarse **desde ahí**, no desde otra carpeta):

```powershell
go mod download
go run main.go
```

La primera vez tarda un poco porque descarga dependencias y compila. Cuando aparezca `Iniciando el servidor en http://localhost:8080 ...`, ya está listo. Dejá esa terminal abierta mientras uses la app; para detener el servidor, presioná `Ctrl + C`.

> Si MongoDB no está corriendo, el servidor tarda unos 30 segundos en arrancar y después falla en todo lo que usa la base (registro, login, etc.). En ese caso, volvé al paso 2.

### 5. Crear un usuario

1. Abrí [http://localhost:8080](http://localhost:8080) en el navegador.
2. Hacé clic en **Registrarse** y creá una cuenta.

La base de datos `rec_coders` se crea sola con el primer registro. Con esa cuenta ya podés usar la app como usuario: armar rutinas, marcarlas como realizadas y ver tu progreso.

### 6. Crear un administrador (opcional)

Todas las cuentas nuevas son de usuario común, y desde la app no se puede crear un admin. Para convertir una cuenta en admin:

1. Registrá desde la app la cuenta que va a ser admin (paso 5).
2. En una terminal, abrí la consola de MongoDB:
   ```powershell
   mongosh
   ```
3. Escribí estos dos comandos, reemplazando el email por el de esa cuenta:
   ```js
   use rec_coders
   db.users.updateOne({ email: "admin@ejemplo.com" }, { $set: { rol: "Admin" } })
   ```
   Si salió bien, la respuesta incluye `modifiedCount: 1`. Para salir de la consola, escribí `exit`.
4. En la app, cerrá sesión y volvé a entrar con esa cuenta. Ahora vas a entrar al **Panel de administración**.

### 7. Cargar ejercicios

El proyecto no trae datos de ejemplo, así que el catálogo de ejercicios arranca vacío. Desde el panel de admin, entrá a **Gestionar Ejercicios** y cargá los primeros. Después, los usuarios ya los van a ver en el catálogo y los van a poder sumar a sus rutinas.

## Estructura del proyecto

```
REC_Coders/
├── main.go               # Punto de entrada: arma dependencias y levanta el servidor
└── backend/
    ├── auth/             # JWT y hash de contraseñas
    ├── database/         # Conexión a MongoDB
    ├── dto/              # Objetos de entrada/salida de la API
    ├── handlers/         # Controladores HTTP y páginas
    ├── middleware/       # Autenticación y control de roles
    ├── models/           # Modelos de datos
    ├── repositories/     # Acceso a MongoDB
    ├── routes/           # Definición de rutas
    ├── services/         # Lógica de negocio
    ├── static/           # CSS y JS del frontend
    ├── templates/        # Vistas HTML
    └── utils/
```

## Páginas

Son las direcciones que se abren en el navegador.

| Dirección | Qué muestra |
|---|---|
| `/` | Inicio |
| `/register` | Registro |
| `/login` | Inicio de sesión |
| `/user` | Panel del usuario |
| `/profile` | Perfil |
| `/user/progress` | Progreso del usuario |
| `/exercises/catalog` | Catálogo de ejercicios |
| `/admin` | Panel de administración |
| `/admin/exercises` | Gestión de ejercicios (admin) |
| `/admin/users` | Listado de usuarios (admin) |
| `/admin/logs` | Logs de actividad (admin) |

## API

Son las rutas que usa el frontend por detrás para leer y guardar datos.

| Método | Ruta | Qué hace | Acceso |
|---|---|---|---|
| POST | `/auth/register` | Registrar un usuario | Público |
| POST | `/auth/login` | Iniciar sesión | Público |
| POST | `/auth/logout` | Cerrar sesión | Con sesión |
| GET | `/exercises` | Buscar ejercicios | Con sesión |
| GET / PUT | `/user/users/me` | Ver o editar el perfil propio | Usuario |
| PATCH | `/user/users/me/password` | Cambiar la contraseña | Usuario |
| GET | `/user/routines/mine` | Listar mis rutinas | Usuario |
| POST | `/user/routines` | Crear una rutina | Usuario |
| GET / PUT / DELETE | `/user/routines/:id` | Ver, editar o borrar una rutina | Usuario |
| POST | `/user/workouts/:routineID/done` | Marcar una rutina como realizada | Usuario |
| GET | `/user/workouts/mine` | Historial de entrenamientos | Usuario |
| GET | `/user/stats` | Estadísticas personales | Usuario |
| POST | `/admin/exercises` | Crear un ejercicio | Admin |
| GET / PUT / DELETE | `/admin/exercises/:id` | Ver, editar o borrar un ejercicio | Admin |
| GET | `/admin/allUsers` | Listar usuarios | Admin |
| GET | `/admin/allLogs` | Ver logs | Admin |
| GET | `/stats/global` | Estadísticas globales | Admin |

El detalle completo está en [`backend/routes/routes.go`](backend/routes/routes.go).

## Integrantes

- **Francisco Cicarelli**
- **Emanuel Eier**
- **Tomás Rossa**

