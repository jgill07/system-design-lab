# Roadmap

36 lecciones en 6 fases. Un acortador de URLs que crece lección a lección.

```
Fase 0          Fase 1          Lección 10       Fase 2          Fase 3        Fase 4          Fase 5
Plantear   →    Fundamentos →   Observability →  Pensar en  →    Patrones →    Diseños    →    Operar en el
y medir                                          escala                        completos       mundo real
01–03           04–09           10               11–17           18–27         28–31           32–36
```

## Punto de reanudación

- **Lección:** 01 · Requirements and baseline
- **Sesión:** 1 (sin empezar)
- **Siguiente paso:** empezar la lección 01

## Cómo leer las tablas

| Columna | Significado |
|---|---|
| Dónde | **S** = en el acortador · **L** = laboratorio aparte en `labs/` · **D** = diseño en papel, sin construir |
| Estado | ⬜ pendiente · 🟡 en curso · ✅ terminada (solo cuando yo lo confirmo) |

El título de cada lección se convierte en enlace a su carpeta cuando la
lección empieza.

## Fase 0 · Plantear y medir

| # | Lección | Conceptos | Laboratorio | Dónde | Estado |
|---|---|---|---|---|---|
| 01 | Requirements and baseline | Requisitos funcionales y no funcionales, SLI/SLO/SLA | Escribir los requisitos del acortador; levantar la versión mínima (API + Postgres) | S | ⬜ |
| 02 | Latency and percentiles | Latencia, throughput, p50/p95/p99, saturación | Primera prueba con k6: promedio frente a p99, y en qué punto se satura | S | ⬜ |
| 03 | Back-of-the-envelope | QPS, almacenamiento, ancho de banda, números de latencia | Estimar el tamaño de 100M de URLs; cargar 1M y medir | S | ⬜ |

## Fase 1 · Fundamentos

| # | Lección | Conceptos | Laboratorio | Dónde | Estado |
|---|---|---|---|---|---|
| 04 | Networking | DNS, TCP, TLS, costo de un round trip, connection pooling | Agregar latencia entre API y base de datos; conexión nueva frente a reutilizada | S | ⬜ |
| 05 | Load balancing | Escalado vertical y horizontal, servicios sin estado, L4/L7, health checks | Tres copias de la API detrás de un balanceador; apagar una | S | ⬜ |
| 06 | APIs at scale | Paginación, idempotencia, rate limiting, timeouts y reintentos | Offset frente a cursor con 1M de filas; provocar una tormenta de reintentos | S | ⬜ |
| 07 | Data modeling and storage | Patrones de acceso, SQL frente a NoSQL, B-tree frente a LSM-tree, generación de IDs | Comparar estrategias para el código corto: contador, hash, aleatorio | S | ⬜ |
| 08 | Indexes | B-tree, índices compuestos y covering, plan de ejecución | Misma consulta con y sin índice; cuánto encarece las escrituras | S | ⬜ |
| 09 | Transactions | ACID, niveles de aislamiento, anomalías | Dos usuarios piden el mismo alias a la vez; contador de clics que pierde datos | S | ⬜ |

## Lección 10 · Ver el sistema por dentro

Va aquí, antes de escalar, para que todos los laboratorios siguientes se
vean en un panel de métricas y no solo en el resultado de k6.

| # | Lección | Conceptos | Laboratorio | Dónde | Estado |
|---|---|---|---|---|---|
| 10 | Observability | Métricas, logs, trazas, alertas sobre el SLO | Montar el panel de métricas; encontrar una dependencia lenta usando una traza | S | ⬜ |

## Fase 2 · Pensar en escala

| # | Lección | Conceptos | Laboratorio | Dónde | Estado |
|---|---|---|---|---|---|
| 11 | Caching | Cache-aside, write-through, TTL, invalidación, avalanchas, Bloom filter | Redis delante de las redirecciones; medir hit rate; provocar una avalancha | S | ⬜ |
| 12 | CDN and HTTP caching | Cabeceras de caché, caché en el borde, 301 frente a 302 | Un caché HTTP delante del sistema; qué se pierde en analítica con un 301 | S | ⬜ |
| 13 | Replication | Líder y seguidores, síncrona frente a asíncrona, retraso, failover | Réplica de Postgres; crear un enlace y no encontrarlo al leer | S | ⬜ |
| 14 | Coordination | Elección de líder, consenso (la idea de Raft), split brain, relojes | Clúster de tres nodos de etcd; apagar al líder y partir la red | L | ⬜ |
| 15 | Sharding | Particionado por rango y por hash, shard key, claves calientes | Repartir el acortador en tres bases de datos; una clave caliente | S | ⬜ |
| 16 | Consistent hashing | Anillo de hash, nodos virtuales | Agregar un shard: datos que se mueven con módulo frente a consistent hashing | S | ⬜ |
| 17 | CAP and consistency | CAP, PACELC, consistencia fuerte y eventual, read-your-writes | Partir la red entre nodos y elegir: rechazar escrituras o aceptar divergencia | S | ⬜ |

## Fase 3 · Patrones

El orden dentro de esta fase es flexible.

| # | Lección | Conceptos | Laboratorio | Dónde | Estado |
|---|---|---|---|---|---|
| 18 | Scaling reads | Integrar caché, réplicas y CDN; encontrar el cuello de botella | Lecturas × 10: qué se rompe primero y por qué | S | ⬜ |
| 19 | Scaling writes | Colas, streams, backpressure, lotes | Registrar cada clic: escritura directa frente a Kafka con consumidor por lotes | S | ⬜ |
| 20 | Service boundaries | Monolito frente a microservicios, síncrono frente a asíncrono, eventos | Separar analítica como servicio; apagarla y ver si las redirecciones siguen | S | ⬜ |
| 21 | Real-time updates | Polling, SSE, WebSockets, pub/sub | Contador de clics en vivo: polling frente a SSE | S | ⬜ |
| 22 | Long-running tasks | Workers, reintentos, dead-letter queue | Verificar la URL destino en segundo plano; worker que muere a mitad | S | ⬜ |
| 23 | Multi-step processes | Sagas, outbox, at-least-once e idempotencia | Compra de un plan: cobrar, activar, notificar; fallo entre pasos | L | ⬜ |
| 24 | Contention | Locks optimistas y pesimistas, locks distribuidos | Dos compradores para el mismo asiento | L | ⬜ |
| 25 | Large blobs | Object storage, URLs prefirmadas, subida por partes | Subir un archivo grande a través de la API frente a directo al almacenamiento | L | ⬜ |
| 26 | Text search | Índice invertido, motor de búsqueda | Buscar enlaces: LIKE, full-text de Postgres y OpenSearch | L | ⬜ |
| 27 | Proximity | Geohash, índices espaciales | Lugares cercanos a un punto con un millón de ubicaciones | L | ⬜ |

## Fase 4 · Diseños completos

Aquí no se construye. Yo diseño de principio a fin (requisitos, estimación,
diseño, cuellos de botella, trade-offs), Claude hace de entrevistador, y
medimos solo el punto más dudoso del diseño.

| # | Lección | Qué entrena | Dónde | Estado |
|---|---|---|---|---|
| 28 | The shortener at 100× | Revisión completa de mi propio sistema | D | ⬜ |
| 29 | News feed | Fan-out al escribir frente a fan-out al leer | D | ⬜ |
| 30 | Chat | Orden de mensajes y garantías de entrega | D | ⬜ |
| 31 | Metrics monitoring | Escrituras masivas y series de tiempo | D | ⬜ |

## Fase 5 · Operar en el mundo real

| # | Lección | Conceptos | Laboratorio | Dónde | Estado |
|---|---|---|---|---|---|
| 32 | Reliability | Redundancia, circuit breakers, degradación controlada | Redis se cae: el sistema sigue respondiendo, más lento | S | ⬜ |
| 33 | Changing a running system | Migraciones sin caída, canary, blue-green, feature flags | Cambiar una columna bajo carga sin un solo error | S | ⬜ |
| 34 | Disaster recovery | Backups, RPO y RTO, varias regiones | Borrar la base de datos, restaurarla y medir cuánto se perdió | S | ⬜ |
| 35 | Security | Autenticación, autorización, cifrado, abuso, modelo de amenazas | Enumerar códigos secuenciales; el acortador usado para phishing | S | ⬜ |
| 36 | Cost | Costo por petición, dónde se va el dinero | Poner precio a la arquitectura final con tarifas públicas, en tres tamaños de tráfico | S | ⬜ |

## Fuera del roadmap, a propósito

| Tema | Por qué queda fuera |
|---|---|
| Servicios de un proveedor de nube concreto, Kubernetes | El roadmap enseña conceptos que valen en cualquier proveedor |
| Analítica y pipelines de datos (OLTP frente a OLAP, data warehouses) | Es casi una especialidad aparte |
| Sistemas de IA (servir modelos, RAG) | Otra rama; candidato a un segundo roadmap |

## Backlog

Ideas buenas que harían crecer una lección. Se anotan aquí y se deciden
después.

- (vacío)

## Registro de progreso

| Fecha | Lección | Nota |
|---|---|---|
| | | |
