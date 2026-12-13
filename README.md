# 🛒 Sistema de Gestión de E-commerce en Go

**Proyecto Final – Programación Orientada a Objetos**
**El impacto de las nuevas tecnologías en la sociedad: visualización del futuro**

| | |
|---|---|
| **Universidad** | Universidad Internacional del Ecuador (UIDE) |
| **Carrera** | Ingeniería en Sistemas |
| **Integrantes** | Willy Mosquera |
| **Fecha** | 12/12/2026 |
| **Lenguaje** | Go 1.22 o superior (solo biblioteca estándar) |
| **Trabajos anteriores** | [Trabajo Autónomo 1 – Planeación](https://github.com/WillyM7/Trabajo-Autonomo-1_POO) · [Trabajo Autónomo 2 – Desarrollo](https://github.com/WillyM7/Trabajo-Autonomo-2_POO) |

---

## 🎯 Objetivo del programa

Gestionar las operaciones de una tienda en línea (catálogo, clientes, carrito, pedidos, inventario y pagos) aplicando programación orientada a objetos en Go, y exponer esas operaciones como **servicios web REST** que intercambian datos en **JSON**, para que cualquier otra aplicación (web, móvil, Postman, Swagger) pueda usar el sistema.

## ✅ Qué se completó en el proyecto final

El Trabajo Autónomo 2 dejó el sistema funcionando en consola con datos en memoria. En esta etapa se completó lo pendiente:

| Requisito | Cómo se cumple |
|---|---|
| Integrar el proyecto | Los seis módulos del TA1/TA2 funcionan desde la consola **y** desde la API. |
| Servicios web (mínimo 8) | **26 servicios web REST** con `net/http` (paquete `api`). |
| Serialización JSON | `encoding/json`: las entidades implementan `json.Marshaler` mediante DTOs; respuestas, peticiones y archivo de datos en JSON. |
| Persistencia | Los datos se guardan en `datos/tienda.json` y se vuelven a cargar al iniciar. |
| Documentación de la API | Especificación **OpenAPI 3.0** + **Swagger UI** en `/api/docs` y colección de **Postman** en `docs/`. |
| Pruebas | 20 funciones de prueba (`go test ./...`), incluidas las de la API con `httptest`. |

## ▶️ Cómo ejecutar

```bash
go run .              # menú de consola (opción 8 inicia los servicios web)
go run . -api         # solo los servicios web en http://localhost:8080
go run . -api -puerto 9000 -datos otra/ruta.json
go test ./...         # pruebas unitarias
go vet ./...          # análisis estático
```

- La primera vez no existe `datos/tienda.json`, así que se cargan datos de ejemplo (3 categorías, 7 productos y 2 clientes). Después, cada cambio se guarda automáticamente.
- Con el servidor iniciado, abrir **http://localhost:8080/api/docs** para probar los servicios desde el navegador (Swagger UI), o importar `docs/Ecommerce_POO.postman_collection.json` en Postman.

## 🌐 Servicios web

| # | Método | Ruta | Funcionalidad |
|---|---|---|---|
| 1 | GET | `/api/productos` | Consultar productos (`?nombre=`, `?categoria=`) |
| 2 | GET | `/api/productos/{id}` | Buscar producto por ID |
| 3 | POST | `/api/productos` | Registrar producto |
| 4 | PUT | `/api/productos/{id}` | Actualizar producto |
| 5 | DELETE | `/api/productos/{id}` | Eliminar producto (borrado lógico) |
| 6 | GET | `/api/categorias` | Consultar categorías |
| 7 | POST | `/api/categorias` | Registrar categoría |
| 8 | GET | `/api/clientes` | Consultar clientes (`?cedula=`) |
| 9 | GET | `/api/clientes/{id}` | Buscar cliente por ID |
| 10 | POST | `/api/clientes` | Registrar cliente (con dirección opcional) |
| 11 | POST | `/api/clientes/{id}/direcciones` | Agregar dirección de envío |
| 12 | GET | `/api/clientes/{id}/carrito` | Ver carrito con subtotal, IVA y total |
| 13 | POST | `/api/clientes/{id}/carrito` | Agregar producto al carrito |
| 14 | DELETE | `/api/clientes/{id}/carrito/{productoId}` | Quitar producto del carrito |
| 15 | GET | `/api/clientes/{id}/pedidos` | Pedidos de un cliente |
| 16 | GET | `/api/pedidos` | Consultar pedidos (`?estado=`) |
| 17 | GET | `/api/pedidos/{id}` | Buscar pedido por ID |
| 18 | POST | `/api/pedidos` | Registrar pedido (compra) |
| 19 | PATCH | `/api/pedidos/{id}/estado` | Cambiar estado (Enviado, Entregado) |
| 20 | POST | `/api/pedidos/{id}/cancelar` | Cancelar pedido y reponer stock |
| 21 | POST | `/api/pedidos/{id}/pago` | Pagar pedido (tarjeta, transferencia o contra entrega) |
| 22 | GET | `/api/pedidos/{id}/pago` | Consultar pago de un pedido |
| 23 | GET | `/api/pagos` | Consultar todos los pagos |
| 24 | GET | `/api/inventario/alertas` | Productos con stock bajo |
| 25 | POST | `/api/productos/{id}/reponer` | Reponer stock |
| 26 | GET | `/api/productos/{id}/historial` | Historial de movimientos de inventario |

### Ejemplo: consultar un producto

`GET /api/productos/1` → `200 OK`

```json
{
  "id": 1,
  "nombre": "Laptop 14 pulgadas",
  "descripcion": "8 GB RAM, 512 GB SSD",
  "precio": 650,
  "stock": 8,
  "categoria_id": 1,
  "categoria": "Tecnología",
  "activo": true
}
```

### Ejemplo: registrar un pedido

`POST /api/pedidos`

```json
{ "cliente_id": 1, "items": [ { "producto_id": 2, "cantidad": 2 }, { "producto_id": 7, "cantidad": 1 } ] }
```

Respuesta `201 Created`: el pedido con sus detalles, `subtotal`, `iva` (15 %) y `total`; el stock se descuenta y queda registrado en el historial de inventario.

### Errores

Los errores también se devuelven en JSON, con el código HTTP que corresponde:

```json
{ "error": "cédula: la cédula no es válida", "campo": "cédula", "codigo": 400 }
```

| Código | Cuándo |
|---|---|
| 400 Bad Request | Datos inválidos o JSON mal formado |
| 404 Not Found | El producto, cliente o pedido no existe |
| 409 Conflict | Duplicados, stock insuficiente, cambio de estado no permitido, pedido ya pagado |
| 402 Payment Required | El método de pago rechazó el cobro (cupo, monto máximo) |

## 🗂️ Estructura

```
├── main.go, menu_*.go, simulacion.go  -> menús de consola y modos de ejecución
├── api/          -> servicios web REST, OpenAPI (openapi.json) y Swagger UI
├── modelos/      -> entidades, DTOs y serialización JSON, interfaces y errores
├── servicios/    -> lógica de cada módulo, repositorio genérico y persistencia JSON
├── consola/      -> lectura validada del teclado
└── docs/         -> colección de Postman e infografía de la visualización del futuro
```

## 📚 Contenidos de las cuatro unidades aplicados

| Unidad | Aplicación en el proyecto |
|---|---|
| 1. Fundamentos de Go y POO | Structs y métodos como clases, constructores con validación, composición (`Tienda`, `Pedido` → `DetallePedido`). |
| 2. Encapsulación, interfaces y errores | Campos privados, getters/setters, interfaces `MetodoPago`, `Identificable`, `json.Marshaler`, `http.Handler`; errores propios con `errors.Is`/`errors.As`, traducidos a códigos HTTP. |
| 3. Estructuras de datos | Slices, mapas, mapas índice, mapa de slices (estados), genéricos (`Repositorio[T]`), ordenamiento. |
| 4. Servicios web y JSON | API REST con `net/http`, serialización/deserialización con `encoding/json`, persistencia en archivo, concurrencia segura con `sync.Mutex`, pruebas con `httptest`. |

## 🔭 Visualización del futuro

Infografía de cómo podría evolucionar el sistema hacia 2035 con inteligencia artificial, asistentes de voz, realidad aumentada, pagos biométricos y blockchain, IoT con inventario predictivo y entregas autónomas, junto con su impacto en la sociedad.

![Visualización del futuro](docs/visualizacion_futuro.png)

## 🎥 Videos

- **Video demostrativo de funcionalidades:** https://youtu.be/6aw6047TwYo
- **Video de la visualización del futuro:** https://youtu.be/esA5LQi-s9Q

## 👤 Autor

**Willy Mosquera** – Ingeniería en Sistemas, UIDE
