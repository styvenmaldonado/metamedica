# Metamedica Auth Service (Go)

[![Go Version](https://img.shields.io/github/go-mod/go-version/metamedica/metamedica-auth-go)](https://golang.org/)
[![License](https://img.shields.io/badge/License-Not%20Specified-blue.svg)](https://opensource.org/licenses/MIT)
[![Docker](https://img.shields.io/badge/Docker-Supported-blue.svg?logo=docker)](https://www.docker.com/)

Este es el servicio de autenticación y autorización para la plataforma Metamedica. Es un microservicio en Go responsable de gestionar usuarios, inquilinos (tenants), roles y procesos de autenticación complejos, incluyendo la Autenticación Multi-Factor (MFA), restablecimiento de contraseñas y la emisión de tokens OAuth 2.0 conformes con el estándar SMART on FHIR.

## Arquitectura y Pila Tecnológica

El servicio sigue los principios de **Arquitectura Limpia (Clean Architecture)** para separar las preocupaciones y mantener un bajo acoplamiento entre la lógica de negocio y los detalles de la infraestructura.

-   **Lenguaje:** Go (v1.22+)
-   **Framework API:** `gorilla/mux`
-   **Base de Datos Primaria:** AWS DynamoDB (para persistencia de entidades principales)
-   **Caché y Almacén de Sesiones:** Valkey (un fork de Redis de código abierto) para datos volátiles como códigos de autorización y referencias de tokens.
-   **Arquitectura Orientada a Eventos:** Utiliza el patrón **Transactional Outbox** con AWS EventBridge para publicar eventos de dominio de forma fiable, garantizando la consistencia de los datos.
-   **Infraestructura como Código (IaC):** Terraform para gestionar y provisionar la infraestructura de AWS.
-   **Contenerización:** Docker y Docker Compose para un entorno de desarrollo y despliegue consistente.

## Características Principales

*   **Gestión de Identidades:** Creación, recuperación y gestión del ciclo de vida de usuarios e inquilinos.
*   **Control de Acceso Basado en Roles (RBAC):** Creación, gestión y asignación de roles con permisos detallados.
*   **Servidor de Autorización OAuth 2.0:**
    *   Implementa el flujo de **Authorization Code Grant**.
    *   Emisión y revocación segura de Access Tokens y Refresh Tokens (JWT).
    *   Compatible con el perfil **SMART on FHIR**.
*   **Autenticación Multi-Factor (MFA):** Flujo completo para registrar y verificar factores MFA basados en TOTP.
*   **Procesos de Seguridad:** Flujos seguros para restablecimiento de contraseña.

## Requisitos Previos

Asegúrate de tener las siguientes herramientas instaladas en tu sistema:

*   [Go](https://golang.org/doc/install) (versión 1.22 o superior)
*   [Docker](https://docs.docker.com/get-docker/) y [Docker Compose](https://docs.docker.com/compose/install/)
*   [Terraform](https://learn.hashicorp.com/tutorials/terraform/install-cli)
*   [AWS CLI](https://aws.amazon.com/cli/)
*   [direnv](https://direnv.net/docs/installation.html) (Recomendado para la gestión de variables de entorno)

## Guía de Inicio Rápido

### 1. Clonar y Configurar el Repositorio

```bash
git clone https://github.com/metamedica/metamedica-auth-go.git
cd metamedica-auth-go
```

### 2. Configurar Variables de Entorno

La aplicación se configura mediante variables de entorno. Se utiliza `direnv` para cargarlas automáticamente.

1.  **Copiar el archivo de ejemplo:**
    ```bash
    cp env.example .env
    ```

2.  **Editar `.env`:**
    Abre el archivo `.env` y ajústalo según tu configuración. Es crucial generar una clave segura para `MFA_SECRET_ENCRYPTION_KEY`.
    
    Puedes usar `openssl` para generar una clave hexadecimal de 32 bytes (64 caracteres):
    ```bash
    openssl rand -hex 32
    ```

3.  **Habilitar `direnv`:**
    Permite que `direnv` cargue las variables de entorno en tu shell.
    ```bash
    direnv allow
    ```

### 3. Iniciar el Entorno de Desarrollo

El proyecto utiliza Docker Compose para orquestar todos los servicios necesarios, incluyendo la base de datos, la caché y una simulación de AWS con LocalStack.

El script `localstack/init-terraform.sh` se ejecuta automáticamente al iniciar los contenedores para provisionar la infraestructura (tabla de DynamoDB y bus de EventBridge) usando Terraform.

**Para iniciar todos los servicios, ejecuta:**

```bash
docker-compose up --build
```

Esto iniciará:
-   `localstack`: Simulación de servicios AWS.
-   `valkey`: Servidor de caché en memoria.
-   `app`: El servicio de autenticación (una vez que los demás estén listos).

El servicio de autenticación estará disponible en `http://localhost:8080`.

## Desarrollo

### Ejecutar la Aplicación sin Docker

Para un ciclo de desarrollo más rápido, puedes ejecutar la aplicación directamente en tu máquina local. Asegúrate de que los servicios de Docker (`localstack`, `valkey`) estén en ejecución.

1.  **Inicia las dependencias:**
    ```bash
    docker-compose up -d localstack valkey
    ```

2.  **Carga las variables de entorno:**
    ```bash
    direnv allow
    ```

3.  **Ejecuta la aplicación:**
    ```bash
    go run ./cmd/main.go
    ```

### Ejecutar Pruebas

Para ejecutar todo el conjunto de pruebas unitarias y de integración, usa el comando estándar de Go:

```bash
go test ./...
```

## Endpoints Clave de la API

Todos los endpoints están prefijados con `/v1`.

### Flujo de Autenticación (OAuth 2.0)

-   `GET /v1/authorize`: Inicia el flujo de **Authorization Code Grant**. Redirige al usuario a la página de login si no hay una sesión activa.
-   `POST /v1/login`: Procesa las credenciales del usuario.
-   `POST /v1/token`: Intercambia un código de autorización, refresh token o credenciales de cliente por un `access_token`.
-   `POST /v1/revoke`: Revoca un token de acceso o refresco.

### Gestión de Recursos

-   **Usuarios:** `POST /v1/users`, `GET /v1/users/{id}`, ...
-   **Roles:** `POST /v1/roles`, `GET /v1/roles/{id}`, ...
-   **Inquilinos (Tenants):** `POST /v1/tenants`, `GET /v1/tenants/{id}`, ...
-   **MFA:** `POST /v1/users/{id}/mfa/initiate-enrollment`, ...

> Para una descripción detallada de todos los endpoints, consulta el `README.md` original o explora el código en `internal/delivery/http/handler`.
