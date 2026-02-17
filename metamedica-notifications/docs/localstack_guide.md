# Guía de Ejecución Local con LocalStack y samlocal

Esta guía explica cómo ejecutar y probar el proyecto `metamedica-notifications` localmente utilizando LocalStack y `samlocal`.

## Prerrequisitos

Asegúrate de tener instaladas las siguientes herramientas:

1.  **Docker**: Necesario para ejecutar LocalStack. [Instalar Docker](https://docs.docker.com/get-docker/).
2.  **AWS CLI**: Interfaz de línea de comandos de AWS. [Instalar AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html).
3.  **LocalStack**: Plataforma para emular servicios de AWS localmente.
    ```bash
    pip install localstack
    ```
4.  **aws-sam-cli-local (samlocal)**: Un wrapper para AWS SAM CLI que facilita el uso con LocalStack.
    ```bash
    pip install aws-sam-cli-local
    ```
5.  **Go**: Lenguaje de programación Go (versión 1.x). [Instalar Go](https://golang.org/doc/install).

## Pasos para la Ejecución

### 1. Iniciar LocalStack

La forma más robusta de iniciar LocalStack es utilizando `docker-compose`. 
Se ha creado un archivo `docker-compose.yml` en la raíz del proyecto.

1.  Detén cualquier instancia anterior:
    ```bash
    localstack stop
    ```
    O si usaste docker directamente:
    ```bash
    docker stop localstack-main || true
    ```

2.  Inicia LocalStack en segundo plano:
    ```bash
    docker-compose up -d
    ```

Verifica que esté corriendo:
```bash
docker ps
```
Deberías ver el contenedor con el puerto 4566 mapeado.

### 2. Compilar el Proyecto

Antes de desplegar, necesitas compilar el código Go. El proyecto incluye un `Makefile` para esto.

```bash
make
```
O manualmente:
```bash
sam build
```

### 3. Desplegar con samlocal

Utiliza `samlocal` para desplegar la aplicación en LocalStack. Este comando emula `sam deploy` pero redirige las llamadas a LocalStack.

```bash
samlocal deploy --guided --region us-east-1
```

Sigue las instrucciones en pantalla. Puedes usar los valores por defecto, pero asegúrate de aceptar la creación de roles IAM si se te solicita.

### 4. Probar la Función Lambda

Una vez desplegado, puedes invocar la función de varias maneras.

#### Opción A: Invocar directamente la Lambda

Busca el nombre de la función desplegada (o usa el que definiste en el stack).

```bash
samlocal lambda invoke HelloWorldFunction --event events/event.json
```
*(Nota: Asegúrate de tener un archivo de evento de prueba, por ejemplo `events/event.json`. Si no existe, puedes crear uno simple como `{}`)*.

#### Opción B: Probar a través de API Gateway (si aplica)

Si tu template define una API (como este ejemplo que tiene un evento `Api`), puedes obtener la URL de la API desplegada en LocalStack.

```bash
samlocal apigateway get-rest-apis
```

Toma el `id` de la API y construye la URL:
`http://localhost:4566/restapis/<api_id>/Prod/_user_request_/hello`

O simplemente usa `curl`:

```bash
curl http://localhost:4566/restapis/<api_id>/Prod/_user_request_/hello
```

*(Nota: El formato de la URL puede variar dependiendo de la configuración de LocalStack, pero generalmente sigue ese patrón).*

## Limpieza

Para eliminar los recursos creados en LocalStack:

```bash
samlocal delete
```
