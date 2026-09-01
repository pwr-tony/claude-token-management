# Claude Token Management

Indicador de GNOME Shell que muestra el uso de la sesión actual de Claude Code en tiempo real.

![Screenshot](docs/screenshot.png)

## Características

- **Datos reales de la API**: Obtiene el porcentaje de uso directamente de la API de Anthropic
- **Barra de progreso**: Visualización del uso con colores (naranja/amarillo/rojo)
- **Hora de reset**: Muestra cuánto tiempo falta para que se reinicie el límite
- **Integración D-Bus**: El daemon expone datos vía D-Bus para fácil integración

## Instalación

### Requisitos

- Go 1.22+
- GNOME Shell 45+ (probado en 49)
- Cuenta de Claude Pro/Max con Claude Code

### Pasos

```bash
# 1. Compilar
make build

# 2. Instalar daemon y extensión
make install

# 3. Cerrar sesión y volver a iniciar (requerido para que GNOME detecte la extensión)

# 4. Habilitar la extensión
gnome-extensions enable claude-tokens@orbita.com

# 5. Iniciar el daemon
systemctl --user start claude-token-manager
systemctl --user enable claude-token-manager  # Para iniciar automáticamente
```

## Uso

Una vez instalado:

1. El indicador aparece en la barra superior de GNOME
2. Muestra el porcentaje de uso actual (ej: "11%")
3. La barra de progreso cambia de color según el uso:
   - **Naranja**: Normal (< 70%)
   - **Amarillo**: Warning (70-90%)
   - **Rojo**: Critical (> 90%)
4. Click para ver detalles (uso, tokens, tiempo hasta reset)

## Arquitectura

```
┌─────────────────────────────────────────────────────┐
│            Go Daemon (DDD Structure)                │
│  • Consulta API de Anthropic cada 30 segundos       │
│  • Usa OAuth tokens de Claude Code                  │
│  • Expone datos via D-Bus                           │
└────────────────┬────────────────────────────────────┘
                 │ D-Bus (com.orbita.ClaudeTokens)
                 ↓
┌────────────────────────────────────────────────────┐
│        GNOME Shell Extension (JavaScript)          │
│  • Escucha cambios D-Bus                           │
│  • Renderiza barra de progreso                     │
│  • Muestra hora de reset                           │
└────────────────────────────────────────────────────┘
```

### API Endpoint

El daemon usa el endpoint `/api/oauth/usage` de Anthropic con las credenciales OAuth de Claude Code (`~/.claude/.credentials.json`).

Respuesta de ejemplo:
```json
{
  "five_hour": {
    "utilization": 11.0,
    "resets_at": "2026-07-06T00:00:00Z"
  },
  "limits": [
    {
      "kind": "session",
      "percent": 11,
      "severity": "normal",
      "resets_at": "2026-07-06T00:00:00Z",
      "is_active": true
    }
  ]
}
```

## Comandos de Desarrollo

```bash
# Compilar
make build

# Ejecutar daemon en primer plano
make run

# Probar D-Bus
make test-dbus

# Ver propiedades D-Bus
make show-props

# Limpiar
make clean

# Desinstalar
make uninstall
```

## D-Bus Interface

- **Service**: `com.orbita.ClaudeTokens`
- **Path**: `/com/orbita/ClaudeTokens`
- **Methods**:
  - `GetStatus() → (percentage, status, reset_time, time_until_reset, tokens_used, tokens_limit, has_data)`
  - `GetUsagePercentage() → percentage`
  - `GetResetTime() → reset_time`
- **Signals**: `UsageUpdated(percentage, status)`
- **Properties**: `UsagePercentage`, `Status`, `ResetTime`, `TimeUntilReset`, `HasData`

## Estructura del Proyecto

```
claude-token-management/
├── cmd/
│   ├── daemon/              # Daemon principal
│   └── update-limits/       # CLI para actualización manual
├── internal/
│   ├── domain/              # Entidades y value objects
│   ├── application/         # Servicios y DTOs
│   └── infrastructure/      # API client, D-Bus, persistencia
├── gnome-extension/         # Extensión de GNOME Shell
└── systemd/                 # Servicio de systemd
```

## Troubleshooting

### La extensión no aparece
GNOME Shell en Wayland requiere cerrar sesión y volver a iniciar para detectar nuevas extensiones.

### Error "name already taken"
El daemon ya está corriendo. Usa `pkill -f claude-token-daemon` para detenerlo.

### Sin datos (HasData: false)
Verifica que tienes credenciales válidas en `~/.claude/.credentials.json` y que tu cuenta de Claude tiene un plan activo.

## Licencia

MIT
