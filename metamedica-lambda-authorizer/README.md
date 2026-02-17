# Metamedica Lambda Authorizer

This project implements a custom Lambda Authorizer for AWS API Gateway using Go and AWS SAM. It validates Bearer tokens by checking against a Redis (Valkey) instance.

## Project Structure

- `cmd/authorizer/main.go`: The Lambda function code.
- `template.yaml`: AWS SAM template defining the resources.
- `Makefile`: Build and utility commands.

## Prerequisites

- Go 1.21+
- AWS SAM CLI
- Access to a Redis/Valkey instance

## Setup

1. Initialize Go modules:
   ```bash
   go mod tidy
   ```

2. Build the project:
   ```bash
   make build
   ```

## Local Development

To test locally:

1. Ensure you have a Redis instance running (e.g., via Docker).
2. Create an `env.json` file with your local Redis configuration:
   ```json
   {
     "AuthorizerFunction": {
       "VALKEY_ADDR": "host.docker.internal:6379"
     }
   }
   ```
3. Run `sam local invoke`:
   ```bash
   sam local invoke AuthorizerFunction -e events/event.json --env-vars env.json
   ```

## Deployment

Deploy to AWS using SAM:

```bash
sam deploy --guided
```


## Integración con otros Proyectos SAM

### 1. Despliegue en AWS (Producción)

En un entorno real, este Authorizer se despliega como una pila independiente. Otros proyectos referencian su ARN.

1. Despliega este proyecto y obtén el `AuthorizerFunctionArn` de los outputs.
2. En tu proyecto API (Consumer), configura el Authorizer en `template.yaml`:

```yaml
Resources:
  MyApi:
    Type: AWS::Serverless::Api
    Properties:
      Auth:
        DefaultAuthorizer: LambdaTokenAuthorizer
        Authorizers:
          LambdaTokenAuthorizer:
            FunctionPayloadType: REQUEST
            FunctionArn: arn:aws:lambda:region:account-id:function:metamedica-authorizer # ARN real
            Identity:
              Headers:
                - Authorization
              ReauthorizeEvery: 0
```

### 2. Testing Local (sam local start-api)

`sam local` no puede invocar funciones de otros stacks desplegados ni de otros directorios fácilmente. Para probar tu API **junto** con este Authorizer en local, sigue esta estrategia de "Template Compuesto":

1. En tu proyecto API, crea un archivo temporal `template.local.yaml`.
2. Copia la definición de `AuthorizerFunction` de este proyecto y pégala en `template.local.yaml`.
3. Ajusta el `CodeUri` para que apunte a la ruta relativa de este proyecto (ej: `../metamedica-lambda-authorizer`).
4. Referencia este authorizer local en tu API usando `FunctionArn: !GetAtt AuthorizerFunction.Arn`.

Ejemplo de `template.local.yaml` en el proyecto API:

```yaml
Resources:
  # ... Tus recursos de API ...
  MyApi:
    Type: AWS::Serverless::Api
    Properties:
      Auth:
        DefaultAuthorizer: LocalLambdaAuthorizer
        Authorizers:
          LocalLambdaAuthorizer:
            FunctionPayloadType: REQUEST
            FunctionArn: !GetAtt AuthorizerFunction.Arn # Referencia interna local

  # Copia esto del template del Authorizer
  AuthorizerFunction:
    Type: AWS::Serverless::Function
    Metadata:
      BuildMethod: makefile
    Properties:
      CodeUri: ../metamedica-lambda-authorizer # <--- IMPORTANTE: Ruta relativa al código
      Handler: bootstrap
      Runtime: provided.al2
      Environment:
        Variables:
          VALKEY_ADDR: "host.docker.internal:6379" # Redis local
```

5. Ejecuta tu API localmente usando este template compuesto:
```bash
sam local start-api -t template.local.yaml --env-vars env.json
```
