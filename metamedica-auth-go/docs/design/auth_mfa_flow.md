# Diseño de Flujo de Autenticación y MFA

Este documento describe el diseño detallado para la implementación de la autenticación con Autenticación de Multifactor (MFA) y el flujo de registro de MFA en Metamedica Auth.

## 1. Flujo de Autenticación (Login)

El proceso de inicio de sesión se actualizará para manejar desafíos de MFA cuando sea necesario.

### Diagrama de Flujo (Mermaid)

```mermaid
sequenceDiagram
    participant User as Usuario
    participant Browser as Navegador
    participant Server as Servidor (LoginController)
    participant Service as UserService

    User->>Browser: Ingresa Email/Password
    Browser->>Server: POST /login (username, password)
    Server->>Service: Authenticate(email, password, nil)
    
    alt Credenciales Inválidas
        Service-->>Server: Error (InvalidCredentials)
        Server-->>Browser: Renderiza Login + Error
    else Credenciales Válidas, MFA Requerido
        Service-->>Server: Error (MFAEnrollmentRequired o MFAChallenge)
        Server->>Browser: Renderiza Pantalla Challenge MFA (con Token Temporal)
        User->>Browser: Ingresa Código OTP (6 dígitos)
        Browser->>Server: POST /login/mfa (otp, session_token)
        Server->>Service: ValidateMFA(user_id, otp)
        
        alt OTP Inválido
            Service-->>Server: Error
            Server-->>Browser: Renderiza Challenge + Error
        else OTP Válido
            Service-->>Server: User (Authenticated)
            Server-->>Browser: Crea Sesión + Redirect (Success)
        end
        
    else Credenciales Válidas, No MFA
        Service-->>Server: User (Authenticated)
        Server-->>Browser: Crea Sesión + Redirect (Success)
    end
```

### Cambios Arquitectónicos Requeridos

Actualmente, `UserService.Authenticate` requiere `password` en cada llamada. Esto obliga al cliente a reenviar la contraseña junto con el OTP, lo cual es inseguro si se almacena en el cliente (HTML).

**Propuesta de Mejora:**
1.  **Estado Intermedio (Pre-Auth Session):** Cuando la contraseña es correcta pero falta MFA, el servidor debe generar un `pre_auth_token` (JWT de corta duración o Cookie firmada) que identifique al usuario y el estado `mfa_pending`.
2.  **Nuevo Método en UserService:** Implementar `VerifyMFA(ctx, userID, otp)` que no requiera contraseña, sino que confíe en que la identidad del usuario ya fue validada (garantizado por el `pre_auth_token` en el controlador).

### Especificación de UI: Pantalla de Login
Archivo: `web/templates/login.html` (Existente)
*   **Estado Normal**: Muestra campos Email y Password.
*   **Estado MFA Challenge**: Si el servidor retorna el estado `mfa_pending`, este template (o uno nuevo `mfa_challenge.html`) debe mostrar:
    *   Título: "Verificación de dos pasos"
    *   Texto: "Ingresa el código de 6 dígitos generado por tu aplicación autenticadora."
    *   Input: `text` (pattern generic `[0-9]*`, autocomplete `one-time-code`).
    *   Botón: "Verificar".

## 2. Flujo de Registro de MFA

Permite a un usuario autenticado configurar un nuevo factor MFA (TOTP).

### Diagrama de Flujo

```mermaid
sequenceDiagram
    participant User as Usuario
    participant UI as Frontend (Perfil)
    participant API as API (MFA Endpoints)

    User->>UI: Clic en "Activar MFA"
    UI->>API: POST /users/{id}/mfa/initiate-enrollment
    API-->>UI: Retorna { secret, qr_code_url }
    UI->>User: Muestra Código QR y Clave Texto
    User->>User: Escanea QR con App Autenticadora
    User->>UI: Ingresa Código OTP generado
    UI->>API: POST /users/{id}/mfa/complete-enrollment { code: "123456" }
    
    alt Código Correcto
        API-->>UI: 200 OK (Enrolled)
        UI->>User: Muestra "MFA Activado Exitosamente"
    else Código Incorrecto
        API-->>UI: 400 Bad Request
        UI->>User: Muestra Error "Código inválido"
    end
```

### Especificación de UI: Pantalla de Registro (Mockup)

**Pantalla: Configurar MFA (`mfa_setup.html`)**
1.  **Paso 1: Instrucciones**
    *   "Descarga una aplicación como Google Authenticator o Authy."
2.  **Paso 2: Escaneo**
    *   Imagen central: Renderizar `qr_code_image_url` (Base64).
    *   Opción manual: "Si no puedes escanear, usa esta clave: `SECRET_KEY`".
3.  **Paso 3: Verificación**
    *   Input: "Ingresa el código de 6 dígitos".
    *   Botón: "Activar".

## 3. Análisis de Brechas (Gap Analysis)

| Componente | Estado Actual | Acción Requerida |
|------------|---------------|------------------|
| **UserService** | `Authenticate` monolítico requiere password. | **Refactor**: Dividir lógica o crear `VerifyLoginMFA`. |
| **LoginHandler** | Solo maneja `POST /login` básico. | **Update**: Manejar error `MFA_REQUIRED`, establecer `pre_auth_session`, renderizar vista MFA. |
| **Templates** | Solo existe `login.html`. | **Create**: Crear `mfa_challenge.html`. |
| **Routes** | Faltan rutas para postear solo OTP en login. | **Add**: `POST /login/mfa` o adaptar `POST /login` para aceptar `mfa_token`. |

## 4. UI Estilo (Tailwind CSS)

Se recomienda usar Tailwind para una UI moderna y consistente.

**Ejemplo de Estilo para Input OTP:**
```html
<input 
  type="text" 
  inputmode="numeric" 
  pattern="[0-9]*" 
  maxlength="6"
  class="tracking-[0.5em] text-center text-2xl w-full p-2 border rounded focus:ring-2 focus:ring-blue-500" 
  placeholder="000000"
/>
```
