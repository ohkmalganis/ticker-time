# Ticker Time v 1.0

Ticker Time es una aplicación de escritorio multiplataforma (Windows y Linux) que se ejecuta en segundo plano.  
Su propósito es emitir un **beep de alarma** en intervalos configurables (1, 5, 10, 30 o 60 minutos) tomando como referencia la hora del sistema.

Cuenta con un panel de configuración sencillo que permite elegir el intervalo, previsualizar el sonido y controlar la ejecución desde la bandeja del sistema.

---

## Características principales

- Ejecución en segundo plano con ícono en bandeja del sistema.
- Intervalos configurables de 1, 5, 10, 30 y 60 minutos.
- Reproducción de un beep (archivo MP3 corto de 1 segundo).
- Compatible con **Windows** y **Linux**.
- Interfaz gráfica minimalista construida con [Fyne](https://fyne.io/).

---

## Requisitos previos

- **Go** `>= 1.21`
- **Fyne** `v2`
- Acceso a internet para instalar dependencias mediante `go mod tidy`.

### Dependencias opcionales (Linux)

En algunos entornos Linux, puede ser necesario instalar dependencias adicionales para compilar y ejecutar aplicaciones gráficas con soporte de audio:

```bash
sudo apt update
sudo apt install -y \
  build-essential pkg-config \
  libasound2-dev \
  libgl1-mesa-dev mesa-common-dev \
  xorg-dev libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev libxxf86vm-dev \
  libayatana-appindicator3-dev
 ```

### Estructura del proyecto

```
├── cmd/
│   └── app/
│       └── main.go        # Punto de entrada principal
├── internal/
│   ├── assets/            # Íconos, sonidos y recursos embebidos
│   ├── audio/             # Lógica para reproducir el beep
│   ├── timer/             # Motor de temporizador configurable
│   └── ui/                # Ventana de configuración y bandeja del sistema
├── go.mod
└── README.md

```

### Ejecucion en entorno local

1. Clonar el repositorio

```
git clone https://github.com/ohkmalganis/ticker-time.git
cd ticker-time
```

2. Instalar dependencias:

```
go mod tidy
```

3. Ejecutar en modo desarrollo:

```
go run ./cmd/app/main.go
```

### Compilación y despliegue en Linux

1. Compilar el binario:

```
go build -o ticker-time ./cmd/app/main.go
```

2. Mover el binario a un directorio accesible (ejemplo /usr/local/bin):

```
sudo mv ticker-time /usr/local/bin/
```

3. Ejecutar la aplicación:

```
ticker-time &
```

4. Opcional) Crear un servicio en systemd para ejecución automática en segundo plano.

### Compilación y despliegue en Windows

1. Compilar el binario desde Windows:

```
go build -o ticker-time.exe .\cmd\app\main.go
```

2. Ejecutar el archivo:

```
.\ticker-time.exe
```

3. Para iniciar con Windows, colocar un acceso directo a ticker-time.exe en la carpeta Inicio:

```
%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup
```

### Módulos usados

Fyne v2 – Framework UI multiplataforma.

[Beep/Audio interno] – Lógica de reproducción de sonido (Go estándar + librerías incluidas).

Go embed – Para empaquetar recursos como íconos y sonidos.

### Licencia

Ticker Time es software de libre uso, modificación y distribución.
Está autorizado bajo los siguientes términos:

Puedes usar, copiar, modificar y distribuir este software sin restricciones.

Puedes integrarlo en proyectos comerciales o personales.

Se debe respetar la autoría original indicando:
"**Desarrollado por Trydent Services**"

### Derechos de autor

**© 2025 Trydent Services. Todos los derechos reservados.**

Proyecto liberado con fines de libre uso, modificación y ampliación bajo reconocimiento de autoría.