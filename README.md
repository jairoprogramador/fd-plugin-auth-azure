# fd-plugin-auth-azure: Autenticación con Azure

[![Go Reference](https://pkg.go.dev/badge/github.com/jairoprogramador/fd-plugin-auth-azure.svg)](https://pkg.go.dev/github.com/jairoprogramador/fd-plugin-auth-azure)

**¿Cansado de reinventar la rueda de la autenticación en cada proyecto? `fd-plugin-auth-azure` es un plugin de autenticación gRPC, diseñado para desacoplar y delegar la lógica de autenticación con Azure de tu aplicación principal.**

Construido con Go, este plugin se ejecuta como un proceso hijo independiente, comunicándose con tu aplicación anfitriona de una manera segura y eficiente. Es la pieza que te falta para crear sistemas modulares, robustos y fáciles de mantener.

---

## ✨ Características Principales

*   **Arquitectura de Plugin Robusta**: Se ejecuta como un proceso separado, garantizando que un fallo en el plugin no afecte a tu aplicación principal.
*   **Comunicación Segura y Eficiente**: Utiliza **Unix Domain Sockets** en Linux/macOS y **TCP sobre loopback** en Windows, eliminando la exposición a la red y maximizando el rendimiento.
*   **Ciclo de Vida a Prueba de Fallos**: El plugin se detiene automáticamente y de forma segura si la aplicación anfitriona se cierra, ya sea de forma normal o por un crash. ¡No más procesos huérfanos!
*   **API Genérica y Extensible**: La API gRPC está diseñada con un contrato genérico, permitiendo su futura extensión a otros proveedores de autenticación (AWS Cognito, Google, Okta) sin romper la compatibilidad.
*   **Logging Estructurado**: Emite logs en formato JSON, listos para ser ingeridos, buscados y analizados por plataformas de observabilidad modernas.
*   **Diseño Sólido**: Sigue los principios SOLID, con una clara separación de responsabilidades que facilita el testeo y el mantenimiento.
*   **Altamente Testeado**: Cobertura de pruebas unitarias para la lógica de negocio y el código de infraestructura.

## 🚀 ¿Por Qué Usar Este Plugin?

En el desarrollo de software moderno, la agilidad y el desacoplamiento son clave. En lugar de incrustar la lógica de autenticación de Azure directamente en tu aplicación, este plugin te permite:

1.  **Delegar la Complejidad**: Tu aplicación principal ya no necesita conocer los detalles del SDK de Azure. Simplemente inicia el plugin y le pide que autentique.
2.  **Actualizaciones Independientes**: Puedes actualizar la lógica de autenticación o el SDK de Azure modificando y recompilando solo el plugin, sin tocar tu aplicación principal.
3.  **Seguridad por Aislamiento**: Al ejecutarse en su propio proceso, el plugin aísla los secretos y la lógica de autenticación, reduciendo la superficie de ataque de tu aplicación.
4.  **Reutilización**: ¿Tienes múltiples servicios que necesitan autenticación? Todos pueden usar el mismo plugin estandarizado.

## 🛠️ Cómo Funciona: El "Handshake"

El mecanismo de comunicación es simple pero poderoso:

1.  La aplicación anfitriona ejecuta el binario del plugin.
2.  El plugin se inicia, crea un listener (Unix Domain Socket o TCP) y escribe la dirección de este listener en su **salida estándar (`stdout`)**.
3.  La aplicación anfitriona lee esta dirección de `stdout` y la usa para establecer una conexión gRPC con el plugin.
4.  El plugin detecta el cierre de su `stdin` para saber si el proceso anfitrión ha terminado, garantizando una limpieza automática.


## 📋 Definición de la API (`proto`)

El contrato gRPC está definido en `proto/auth.proto` y expone un `AuthService` con tres métodos:

*   `Authenticate`: Inicia un flujo de autenticación y devuelve un token.
*   `Validate`: Comprueba si un token existente es válido.
*   `Refresh`: Renueva un token caducado usando un refresh token.

### Mensaje `AuthConfig`
El mensaje de configuración es híbrido, combinando campos comunes y un mapa para extensibilidad.

```proto
message AuthConfig {
  // Campos comunes a la mayoría de proveedores OAuth2
  string client_id = 1;
  string client_secret = 2;
  string scope = 3;

  // Mapa para campos específicos del proveedor (ej: "tenant_id", "region")
  map<string, string> extra = 4;
}
```

## 📦 Instalación y Uso

Para usar este paquete en tu propio proyecto Go:

```sh
go get github.com/jairoprogramador/fd-plugin-auth-azure
```

## 🏗️ Cómo Construir el Plugin

Para compilar el binario del plugin desde la fuente:

```sh
# Sitúate en la raíz del proyecto
go build -o auth-azure-plugin ./cmd/auth-azure
```

## ✅ Ejecutar las Pruebas

Para verificar la calidad y el correcto funcionamiento del código:

```sh
go test ./...
```

---

**¡Contribuciones son bienvenidas!**
