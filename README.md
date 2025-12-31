# go-ratelimiter

Proyecto ejemplo de un Rate Limiter implementado en Go.

Resumen
-------
Este repositorio contiene un Rate Limiter de tipo *gateway* diseñado para colocarse delante de APIs o microservicios y controlar la tasa de peticiones por cliente (por IP, por API key u otro identificador). Actúa como punto de entrada (gateway) y aplica políticas de limitación antes de que las solicitudes lleguen a los servicios internos.

Características principales
- Implementado en Go usando la biblioteca estándar.
- Comportamiento tipo *gateway*: intercepta y decide aceptar/rechazar peticiones.
- Middleware simple para logging y control de rutas.

Cómo funciona (resumen)
- El gateway recibe la petición y ejecuta middlewares (p. ej. logging, validación de ruta).
- El Rate Limiter aplica las reglas configuradas (por IP, por cliente) y devuelve 429 cuando se excede la cuota.
- Si la petición está permitida, se reenvía al handler correspondiente.

Uso rápido
----------
1. Ejecutar el servicio mock/API:

```bash
cd API-Mock
go run main.go
```

2. Probar endpoints locales (ej.: `/health`, `/user`)

Cómo ejecutar el Rate Limiter (gateway)
------------------------------------

El proyecto incluye dos componentes:

- `API-Mock`: un servidor mock que escucha en `:8000` y expone endpoints de ejemplo.
- El Rate Limiter (gateway): el programa principal en la raíz del repositorio que actúa como proxy inverso y aplica la limitación; por defecto escucha en `:8080` y reenvía al `API-Mock`.

Pasos para ejecutar localmente:

1. En una terminal, arranca el mock API:

```bash
cd API-Mock
go run main.go
```

2. En otra terminal, arranca el Rate Limiter (gateway):

```bash
# desde la raíz del repo
go run main.go
```

3. Probar via curl o Postman apuntando al gateway (puerto 8080). Ejemplo con `curl`:

```bash
curl -i http://localhost:8080/health
curl -i http://localhost:8080/users
```

Notas de configuración
----------------------
- El backend y el límite de solicitudes se configuran en [main.go](main.go) (variables `backend` y `request`). Cámbialas y recompila si necesitas otro backend o cuota.
- Para producción es recomendable parametrizar mediante variables de entorno o un archivo de configuración.

Verificación de latencia
------------------------
- El middleware de logging muestra el tiempo de procesamiento en el servidor (ms). Herramientas cliente como Postman muestran tiempo total (RTT) que incluye la latencia de red y del cliente.
