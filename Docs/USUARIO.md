# Manual de Usuario - ExtreamFS

## Sistema de Archivos EXT2

**Versión:** 1.0  
**Fecha:** Diciembre 2025

---

## Tabla de Contenidos

1. [Introducción](#1-introducción)
2. [Requisitos del Sistema](#2-requisitos-del-sistema)
3. [Instalación y Configuración](#3-instalación-y-configuración)
4. [Interfaz de Usuario](#4-interfaz-de-usuario)
5. [Guía de Uso](#5-guía-de-uso)
6. [Comandos Disponibles](#6-comandos-disponibles)
7. [Ejemplos de Uso](#7-ejemplos-de-uso)
8. [Solución de Problemas](#8-solución-de-problemas)

---

## 1. Introducción

**ExtreamFS** es una aplicación web que simula un sistema de archivos EXT2 (Extended File System 2). Permite crear y administrar discos virtuales, particiones, sistemas de archivos, usuarios, grupos, directorios y archivos, todo a través de una interfaz gráfica intuitiva con un editor de código integrado.

### Características principales:
- Creación y eliminación de discos virtuales
- Gestión de particiones (Primarias, Extendidas y Lógicas)
- Formateo de particiones con sistema EXT2
- Sistema de usuarios y grupos
- Creación de directorios y archivos
- Generación de reportes visuales (MBR, Disk, Inodes, Blocks, etc.)

![Pantalla Principal](./img/1.png)

---

## 2. Requisitos del Sistema

### Software requerido:
- **Node.js** versión 18.x o superior
- **pnpm** (gestor de paquetes)
- **Go** versión 1.21 o superior
- **Graphviz** (para generación de reportes visuales)
- Navegador web moderno (Chrome, Firefox, Edge)

### Requisitos de hardware:
- Procesador: 1 GHz o superior
- RAM: 2 GB mínimo
- Espacio en disco: 500 MB disponibles

---

## 3. Instalación y Configuración

### 3.1 Instalación del Backend

1. Navegue a la carpeta `Backend`:
```bash
cd Backend
```

2. Ejecute el servidor:
```bash
go run main.go
```

3. Verifique que el servidor esté corriendo en el puerto 8080:
```
server running on port 8080...
```

### 3.2 Instalación del Frontend

1. Navegue a la carpeta `Frontend`:
```bash
cd Frontend
```

2. Instale las dependencias:
```bash
pnpm install
```

3. Inicie el servidor de desarrollo:
```bash
pnpm dev
```

4. Abra su navegador en la URL indicada (generalmente `http://localhost:5173`)


---

## 4. Interfaz de Usuario

La interfaz de ExtreamFS está diseñada para ser intuitiva y eficiente, con un estilo similar a un IDE moderno.

### 4.1 Vista General

![Vista General de la Interfaz](./img/1.png)

### 4.2 Componentes de la Interfaz

#### 4.2.1 Barra de Herramientas Superior

La barra de herramientas contiene los siguientes botones:

| Botón | Descripción |
|-------|-------------|
| **Load Script** | Carga un archivo de script `.smia` desde su computadora |
| **Execute** | Ejecuta todos los comandos escritos en el editor |
| **Clear Editor** | Limpia el contenido del editor de código |
| **Clear Terminal** | Limpia la salida de la terminal |

![Barra de Herramientas](./img/2.png)

#### 4.2.2 Editor de Código (Monaco Editor)

El editor de código integrado permite:
- Escribir comandos manualmente
- Cargar scripts desde archivos `.smia`
- Resaltado de sintaxis
- Numeración de líneas

![Editor de Código](./img/4.png)

#### 4.2.3 Terminal de Salida

Muestra los resultados de la ejecución de comandos con colores:
- **Morado**: Nombre del comando
- **Verde**: Resultado exitoso
- **Rojo**: Errores
- **Gris**: Información del sistema

La terminal es redimensionable arrastrando el divisor entre el editor y la terminal.

![Terminal de Salida](./img/5.png)

#### 4.2.4 Barra Lateral Derecha

Contiene iconos decorativos que representan funcionalidades del IDE:
- Archivos
- Búsqueda
- Control de versiones
- Depuración
- Extensiones
- Cuenta
- Configuración

![Barra Lateral](./img/3.png)

---

## 5. Guía de Uso

### 5.1 Flujo de Trabajo Típico

El flujo de trabajo típico en ExtreamFS sigue estos pasos:

```
1. Crear disco → 2. Crear particiones → 3. Montar partición → 4. Formatear → 5. Login → 6. Administrar archivos
```

### 5.2 Cargar un Script

1. Haga clic en el botón **"Load Script"**
2. Seleccione un archivo con extensión `.smia`
3. El contenido del archivo se cargará en el editor

![Cargar Script](./img/6.png)

### 5.3 Escribir Comandos Manualmente

1. Haga clic dentro del área del editor
2. Escriba los comandos uno por línea
3. Use `#` al inicio de una línea para agregar comentarios

**Ejemplo:**
```bash
# Este es un comentario
mkdisk -size=10 -unit=M
fdisk -size=5 -unit=M -diskName="VDIC-A.mia" -type=P -name="Part1"
```

### 5.4 Ejecutar Comandos

1. Asegúrese de tener comandos en el editor
2. Haga clic en el botón **"Execute"**
3. Observe los resultados en la terminal

![Ejecutar Comandos](./img/5.png)

### 5.5 Interpretar la Salida

La terminal mostrará mensajes con el formato:
```
nombreComando -> resultado
```

**Ejemplos de mensajes:**
- ✅ `mkdisk -> disk created successfully: /path/to/disk.mia`
- ❌ `fdisk -> error: partition size exceeds available space`

---

## 6. Comandos Disponibles

### 6.1 Gestión de Discos

#### MKDISK - Crear Disco
Crea un nuevo disco virtual.

**Sintaxis:**
```bash
mkdisk -size=<tamaño> -unit=<unidad> [-fit=<ajuste>]
```

**Parámetros:**
| Parámetro | Obligatorio | Descripción | Valores |
|-----------|-------------|-------------|---------|
| `-size` | Sí | Tamaño del disco | Número entero positivo |
| `-unit` | Sí | Unidad de medida | K (KB), M (MB) |
| `-fit` | No | Tipo de ajuste | FF (First Fit), BF (Best Fit), WF (Worst Fit) |

**Ejemplo:**
```bash
mkdisk -size=18 -unit=M
```

---

#### RMDISK - Eliminar Disco
Elimina un disco virtual existente.

**Sintaxis:**
```bash
rmdisk -diskName=<nombre>
```

**Parámetros:**
| Parámetro | Obligatorio | Descripción |
|-----------|-------------|-------------|
| `-diskName` | Sí | Nombre del archivo de disco |

**Ejemplo:**
```bash
rmdisk -diskName="VDIC-A.mia"
```

---

### 6.2 Gestión de Particiones

#### FDISK - Crear Partición
Crea una nueva partición en un disco.

**Sintaxis:**
```bash
fdisk -size=<tamaño> -unit=<unidad> -diskName=<disco> -type=<tipo> -fit=<ajuste> -name=<nombre>
```

**Parámetros:**
| Parámetro | Obligatorio | Descripción | Valores |
|-----------|-------------|-------------|---------|
| `-size` | Sí | Tamaño de la partición | Número entero positivo |
| `-unit` | Sí | Unidad de medida | K (KB), M (MB) |
| `-diskName` | Sí | Nombre del disco | Cadena de texto |
| `-type` | Sí | Tipo de partición | P (Primaria), E (Extendida), L (Lógica) |
| `-fit` | Sí | Tipo de ajuste | FF, BF, WF |
| `-name` | Sí | Nombre de la partición | Cadena de texto |

**Ejemplos:**
```bash
# Partición Primaria
fdisk -size=4 -unit=M -diskName="VDIC-A.mia" -type=P -fit=BF -name="Particion1"

# Partición Extendida
fdisk -size=4 -unit=M -diskName="VDIC-A.mia" -type=E -fit=WF -name="Particion3"

# Partición Lógica (dentro de una extendida)
fdisk -size=1 -unit=M -diskName="VDIC-A.mia" -type=L -fit=FF -name="Logica1"
```


---

### 6.3 Montaje de Particiones

#### MOUNT - Montar Partición
Monta una partición para poder utilizarla.

**Sintaxis:**
```bash
mount -diskName=<disco> -name=<partición>
```

**Parámetros:**
| Parámetro | Obligatorio | Descripción |
|-----------|-------------|-------------|
| `-diskName` | Sí | Nombre del disco |
| `-name` | Sí | Nombre de la partición a montar |

**Ejemplo:**
```bash
mount -diskName="VDIC-A.mia" -name="Particion1"
```

---

#### MOUNTED - Ver Particiones Montadas
Muestra todas las particiones actualmente montadas.

**Sintaxis:**
```bash
mounted
```

**Ejemplo de salida:**
```
mounted -> 
╔══════════════════════════════════════════════════════════════╗
║              MOUNTED PARTITIONS                              ║
╠══════════════════════════════════════════════════════════════╣
║ ID: 5E1A | Disk: VDIC-A.mia | Partition: Particion1          ║
║ ID: 5E4B | Disk: VDIC-B.mia | Partition: Montada4            ║
╚══════════════════════════════════════════════════════════════╝
```

---

### 6.4 Sistema de Archivos

#### MKFS - Formatear Partición
Formatea una partición con el sistema de archivos EXT2.

**Sintaxis:**
```bash
mkfs -id=<id_partición> -type=<tipo>
```

**Parámetros:**
| Parámetro | Obligatorio | Descripción | Valores |
|-----------|-------------|-------------|---------|
| `-id` | Sí | ID de la partición montada | ID asignado al montar |
| `-type` | No | Tipo de formateo | full (completo) |

**Ejemplo:**
```bash
mkfs -id=5E1A -type=full
```


---

### 6.5 Gestión de Usuarios y Sesiones

#### LOGIN - Iniciar Sesión
Inicia sesión en una partición montada.

**Sintaxis:**
```bash
login -id=<id_partición> -user=<usuario> -pass=<contraseña>
```

**Parámetros:**
| Parámetro | Obligatorio | Descripción |
|-----------|-------------|-------------|
| `-id` | Sí | ID de la partición montada |
| `-user` | Sí | Nombre de usuario |
| `-pass` | Sí | Contraseña |

**Ejemplo:**
```bash
login -id=5E1A -user=root -pass=123
```

> **Nota:** El usuario `root` con contraseña `123` se crea automáticamente al formatear.

---

#### LOGOUT - Cerrar Sesión
Cierra la sesión actual.

**Sintaxis:**
```bash
logout
```


---

#### MKGRP - Crear Grupo
Crea un nuevo grupo de usuarios (requiere permisos de root).

**Sintaxis:**
```bash
mkgrp -name=<nombre_grupo>
```

**Ejemplo:**
```bash
mkgrp -name=admin
mkgrp -name=users
```


---

#### MKUSR - Crear Usuario
Crea un nuevo usuario (requiere permisos de root).

**Sintaxis:**
```bash
mkusr -user=<nombre> -pass=<contraseña> -grp=<grupo>
```

**Parámetros:**
| Parámetro | Obligatorio | Descripción |
|-----------|-------------|-------------|
| `-user` | Sí | Nombre del nuevo usuario |
| `-pass` | Sí | Contraseña |
| `-grp` | Sí | Grupo al que pertenecerá |

**Ejemplo:**
```bash
mkusr -user=sebas -pass=12345 -grp=admin
```

---

### 6.6 Gestión de Archivos y Directorios

#### MKDIR - Crear Directorio
Crea un nuevo directorio.

**Sintaxis:**
```bash
mkdir [-p] -path=<ruta>
```

**Parámetros:**
| Parámetro | Obligatorio | Descripción |
|-----------|-------------|-------------|
| `-path` | Sí | Ruta del directorio a crear |
| `-p` | No | Crea directorios padres si no existen |

**Ejemplos:**
```bash
# Crear directorio simple
mkdir -path="/home"
mkdir -path="/home/user"

# Crear ruta recursivamente
mkdir -p -path="/recursive/path/files/test"
```


---

#### MKFILE - Crear Archivo
Crea un nuevo archivo.

**Sintaxis:**
```bash
mkfile [-r] -path=<ruta> -size=<tamaño>
```

**Parámetros:**
| Parámetro | Obligatorio | Descripción |
|-----------|-------------|-------------|
| `-path` | Sí | Ruta completa del archivo |
| `-size` | Sí | Tamaño en bytes |
| `-r` | No | Crea directorios padres si no existen |

**Ejemplos:**
```bash
# Crear archivo simple
mkfile -path="/home/a.txt" -size=700

# Crear archivo con directorios padres
mkfile -r -path="/new/path/file.txt" -size=130
```


---

#### CAT - Ver Contenido de Archivos
Muestra el contenido de uno o más archivos.

**Sintaxis:**
```bash
cat -file1=<ruta> [-file2=<ruta>] [-file3=<ruta>] ...
```

**Ejemplo:**
```bash
cat -file1="/users.txt"
cat -file1="/home/a.txt" -file2="/home/b.log" -file3="/config/f1.txt"
```
---

### 6.7 Reportes

#### REP - Generar Reporte
Genera reportes visuales del sistema de archivos.

**Sintaxis:**
```bash
rep -id=<id_partición> -name=<tipo_reporte> -namereport=<nombre_archivo>
```

**Tipos de reportes disponibles:**

| Tipo | Descripción |
|------|-------------|
| `mbr` | Reporte del Master Boot Record |
| `disk` | Reporte visual del disco |
| `inode` | Reporte de inodos |
| `block` | Reporte de bloques |
| `bm_inode` | Bitmap de inodos |
| `bm_bloc` | Bitmap de bloques |
| `tree` | Árbol del sistema de archivos |
| `sb` | Superbloque |

**Ejemplos:**
```bash
rep -id="5E1A" -name="mbr" -namereport="mbr_reportA1"
rep -id="5E1A" -name="disk" -namereport="disk_reportA1"
rep -id="5E1A" -name="tree" -namereport="tree_reportA1"
```

---

### 6.8 Comandos Auxiliares

#### SHOW - Mostrar Información
Muestra información del disco actual.

**Sintaxis:**
```bash
show
```

---

## 7. Ejemplos de Uso

### 7.1 Ejemplo Completo: Configuración Inicial

Este ejemplo muestra cómo configurar un sistema desde cero:

```bash
# 1. Crear un disco de 18 MB
mkdisk -size=18 -unit=M

# 2. Crear particiones
fdisk -size=4 -unit=M -diskName="VDIC-A.mia" -type=P -fit=BF -name="Particion1"
fdisk -size=5 -unit=M -diskName="VDIC-A.mia" -type=P -fit=BF -name="Particion2"

# 3. Montar la partición
mount -diskName="VDIC-A.mia" -name="Particion1"

# 4. Ver particiones montadas
mounted

# 5. Formatear la partición
mkfs -id=5E1A -type=full

# 6. Iniciar sesión como root
login -id=5E1A -user=root -pass=123

# 7. Crear grupos y usuarios
mkgrp -name=admin
mkusr -user=sebas -pass=12345 -grp=admin

# 8. Cerrar sesión
logout
```

---

### 7.2 Ejemplo: Crear Estructura de Directorios

```bash
# Iniciar sesión
login -id=5E1A -user=sebas -pass=12345

# Crear estructura de directorios
mkdir -path="/home"
mkdir -path="/home/user"
mkdir -path="/home/user/documents"
mkdir -path="/home/user/downloads"
mkdir -path="/var"
mkdir -path="/var/logs"

# Crear directorio recursivamente
mkdir -p -path="/projects/web/frontend/src"

# Crear archivos
mkfile -path="/home/user/readme.txt" -size=100
mkfile -path="/home/user/config.json" -size=50
mkfile -r -path="/projects/web/index.html" -size=200

# Ver contenido
cat -file1="/users.txt"


---

### 7.3 Ejemplo: Generar Todos los Reportes

```bash
# Generar reportes de una partición
rep -id="5E1A" -name="mbr" -namereport="reporte_mbr"
rep -id="5E1A" -name="disk" -namereport="reporte_disk"
rep -id="5E1A" -name="inode" -namereport="reporte_inode"
rep -id="5E1A" -name="block" -namereport="reporte_block"
rep -id="5E1A" -name="bm_inode" -namereport="reporte_bm_inode"
rep -id="5E1A" -name="bm_bloc" -namereport="reporte_bm_block"
rep -id="5E1A" -name="tree" -namereport="reporte_tree"
rep -id="5E1A" -name="sb" -namereport="reporte_superblock"
```

---

## 8. Solución de Problemas

### 8.1 Errores Comunes

| Error | Causa | Solución |
|-------|-------|----------|
| `error: disk not found` | El disco especificado no existe | Verifique el nombre del disco con `mounted` |
| `error: partition not found` | La partición no existe | Verifique el nombre de la partición |
| `error: partition not mounted` | Intenta operar en partición sin montar | Use `mount` primero |
| `error: user not logged in` | No hay sesión activa | Use `login` para iniciar sesión |
| `error: permission denied` | No tiene permisos suficientes | Use usuario root para operaciones administrativas |
| `error: partition size exceeds available space` | No hay espacio suficiente | Reduzca el tamaño o elimine particiones |

### 8.2 El Backend no inicia

1. Verifique que Go esté instalado: `go version`
2. Verifique que esté en la carpeta correcta
3. Revise que el puerto 8080 no esté en uso

### 8.3 El Frontend no conecta con el Backend

1. Verifique que el Backend esté ejecutándose
2. Verifique que no haya errores de CORS en la consola del navegador
3. Confirme que el Backend esté en `http://localhost:8080`

### 8.4 Los reportes no se generan

1. Verifique que Graphviz esté instalado: `dot -version`
2. Verifique permisos de escritura en la carpeta de reportes

---

## Anexos

### A. Estructura de Archivos de Script (.smia)

Los archivos `.smia` son archivos de texto plano que contienen comandos. Cada comando va en una línea separada y los comentarios inician con `#`.

**Ejemplo de archivo script.smia:**
```bash
# Configuración inicial del sistema
mkdisk -size=10 -unit=M
fdisk -size=5 -unit=M -diskName="disco.mia" -type=P -name="part1"
mount -diskName="disco.mia" -name="part1"
mkfs -id=5E1A -type=full
```

### B. Ubicación de Archivos Generados

| Tipo | Ubicación |
|------|-----------|
| Discos | `Backend/disks/` |
| Reportes DOT | `Backend/graphviz/<tipo>/` |
| Reportes PDF/PNG | `Backend/reports/` |

---

## Créditos

**ExtreamFS - EXT2 File System Simulator**

Desarrollado como proyecto del curso de Manejo e Implementación de Archivos en la Universidad de San Carlos de Guatemala - Eduardo Gutierrez

Diciembre 2025