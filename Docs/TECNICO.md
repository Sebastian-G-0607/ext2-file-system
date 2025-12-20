# Manual Técnico - Sistema de Archivos EXT2 Simulado

## Información del Proyecto

| Campo | Valor |
|-------|-------|
| **Curso** | Manejo e Implementación de Archivos |
| **Carnet** | 202300694 |
| **Periodo** | Vacaciones Diciembre 2025 |

---

## Tabla de Contenidos

1. [Descripción de la Arquitectura del Sistema](#1-descripción-de-la-arquitectura-del-sistema)
2. [Explicación de las Estructuras de Datos](#2-explicación-de-las-estructuras-de-datos)
3. [Descripción de los Comandos Implementados](#3-descripción-de-los-comandos-implementados)

---

## 1. Descripción de la Arquitectura del Sistema

### 1.1 Visión General

El proyecto implementa un simulador de sistema de archivos **EXT2** mediante una aplicación web que consta de dos componentes principales:

- **Frontend**: Interfaz de usuario desarrollada en React con Vite
- **Backend**: Servidor API REST desarrollado en Go (Golang)

### 1.2 Diagrama de Arquitectura

```
┌─────────────────────────────────────────────────────────────────────────┐
│                              FRONTEND                                    │
│                         (React + Vite)                                   │
│  ┌─────────────────────────────────────────────────────────────────┐    │
│  │                      Monaco Editor                               │    │
│  │              (Editor de comandos tipo terminal)                  │    │
│  └─────────────────────────────────────────────────────────────────┘    │
│                                │                                         │
│                     POST /parseCommand                                   │
│                    (JSON: { command: "..." })                            │
└────────────────────────────────┼────────────────────────────────────────┘
                                 │
                                 ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                              BACKEND                                     │
│                          (Go - Puerto 8080)                              │
│  ┌─────────────────────────────────────────────────────────────────┐    │
│  │                         main.go                                  │    │
│  │              (Servidor HTTP - Endpoint REST)                     │    │
│  └─────────────────────────────┬───────────────────────────────────┘    │
│                                │                                         │
│                                ▼                                         │
│  ┌─────────────────────────────────────────────────────────────────┐    │
│  │                      analyzer/                                   │    │
│  │          (Lexer - Tokenización y parseo de comandos)             │    │
│  └─────────────────────────────┬───────────────────────────────────┘    │
│                                │                                         │
│           ┌────────────────────┼────────────────────┐                    │
│           ▼                    ▼                    ▼                    │
│  ┌─────────────┐      ┌─────────────┐      ┌─────────────┐              │
│  │  commands/  │      │  structures/│      │   global/   │              │
│  │ (Comandos)  │      │(Estructuras)│      │  (Estado)   │              │
│  └──────┬──────┘      └──────┬──────┘      └──────┬──────┘              │
│         │                    │                    │                      │
│         └────────────────────┼────────────────────┘                      │
│                              ▼                                           │
│                    ┌─────────────────┐                                   │
│                    │     disks/      │                                   │
│                    │ (Archivos .mia) │                                   │
│                    └─────────────────┘                                   │
└─────────────────────────────────────────────────────────────────────────┘
```

### 1.3 Componentes del Sistema

#### 1.3.1 Frontend (React + Vite)

| Archivo | Descripción |
|---------|-------------|
| `App.jsx` | Componente principal con Monaco Editor integrado |
| `main.jsx` | Punto de entrada de la aplicación React |
| `App.css` | Estilos de la interfaz |

**Tecnologías utilizadas:**
- **React 19.2.0**: Framework de UI
- **Vite 7.2.4**: Bundler y servidor de desarrollo
- **Monaco Editor 0.55.1**: Editor de código con resaltado de sintaxis

**Comunicación con Backend:**
```javascript
// Petición POST al backend
fetch('http://localhost:8080/parseCommand', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ command: comandoIngresado })
})
```

#### 1.3.2 Backend (Go)

| Directorio/Archivo | Descripción |
|--------------------|-------------|
| `main.go` | Servidor HTTP, endpoint `/parseCommand` |
| `analyzer/` | Lexer y parser de comandos |
| `commands/` | Implementación de cada comando del sistema |
| `structures/` | Estructuras de datos del sistema de archivos |
| `global/` | Variables globales y estado de sesión |
| `reports/` | Generación de reportes gráficos (Graphviz) |
| `utils/` | Funciones utilitarias |
| `disks/` | Almacenamiento de archivos binarios `.mia` |
| `graphviz/` | Archivos DOT y reportes generados |

**Flujo de procesamiento:**
1. El servidor recibe comandos vía POST en `/parseCommand`
2. El `analyzer.Lexer()` tokeniza y detecta el comando
3. Se invoca el parser específico del comando (`ParseXxxCommand`)
4. El comando ejecuta operaciones sobre las estructuras en disco
5. Se retorna un JSON con el resultado

### 1.4 Almacenamiento de Datos

Los discos virtuales se almacenan como archivos binarios con extensión `.mia` en el directorio `disks/`. Cada archivo representa un disco virtual con su propia estructura MBR, particiones y sistema de archivos.

---

## 2. Explicación de las Estructuras de Datos

### 2.1 MBR (Master Boot Record)

El MBR se ubica al inicio de cada disco virtual y contiene la tabla de particiones.

```go
type MBR struct {
    Mbr_tamano         int32        // Tamaño total del disco en bytes
    Mbr_fecha_creacion float32      // Timestamp de creación (Unix)
    Mbr_dsk_signature  int32        // Firma única del disco (aleatorio)
    Mbr_dsk_fit        [2]byte      // Algoritmo de ajuste: FF, BF, WF
    Mbr_partitions     [4]Partition // Arreglo de 4 particiones
}
```

| Campo | Tamaño | Descripción |
|-------|--------|-------------|
| `Mbr_tamano` | 4 bytes | Tamaño total del disco en bytes |
| `Mbr_fecha_creacion` | 4 bytes | Fecha de creación (timestamp Unix) |
| `Mbr_dsk_signature` | 4 bytes | Número aleatorio único del disco |
| `Mbr_dsk_fit` | 2 bytes | Tipo de ajuste (FF=First Fit, BF=Best Fit, WF=Worst Fit) |
| `Mbr_partitions` | Variable | Arreglo de 4 particiones |

**Ubicación en disco:** Byte 0

### 2.2 Partition

Estructura que representa una partición dentro del MBR.

```go
type Partition struct {
    Part_status      [1]byte  // '0' inactiva, '1' activa
    Part_type        [1]byte  // 'P' primaria, 'E' extendida, 'L' lógica
    Part_fit         [1]byte  // Tipo de ajuste: B, F, W
    Part_start       int32    // Byte de inicio de la partición
    Part_s           int32    // Tamaño en bytes
    Part_name        [16]byte // Nombre de la partición
    Part_correlative int32    // Correlativo de montaje
    Part_id          [4]byte  // ID único de partición (ej: "5E1A")
}
```

| Campo | Tamaño | Descripción |
|-------|--------|-------------|
| `Part_status` | 1 byte | Estado: '0' (libre), '1' (montada) |
| `Part_type` | 1 byte | Tipo: 'P' (primaria), 'E' (extendida), 'L' (lógica) |
| `Part_fit` | 1 byte | Ajuste: 'B' (Best), 'F' (First), 'W' (Worst) |
| `Part_start` | 4 bytes | Posición inicial en bytes |
| `Part_s` | 4 bytes | Tamaño de la partición |
| `Part_name` | 16 bytes | Nombre de la partición |
| `Part_correlative` | 4 bytes | Número correlativo de montaje |
| `Part_id` | 4 bytes | Identificador único |

### 2.3 EBR (Extended Boot Record)

Estructura para manejar particiones lógicas dentro de una partición extendida.

```go
type EBR struct {
    Ebr_part_mount [1]byte  // Estado de montaje: '0' o '1'
    Ebr_part_fit   [1]byte  // Tipo de ajuste
    Ebr_part_start int32    // Inicio de la partición lógica
    Ebr_part_s     int32    // Tamaño de la partición lógica
    Ebr_part_next  int32    // Puntero al siguiente EBR (-1 si no hay)
    Ebr_part_name  [16]byte // Nombre de la partición lógica
}
// Tamaño total: 30 bytes
```

| Campo | Tamaño | Descripción |
|-------|--------|-------------|
| `Ebr_part_mount` | 1 byte | Estado de montaje |
| `Ebr_part_fit` | 1 byte | Tipo de ajuste |
| `Ebr_part_start` | 4 bytes | Byte de inicio |
| `Ebr_part_s` | 4 bytes | Tamaño en bytes |
| `Ebr_part_next` | 4 bytes | Offset del siguiente EBR |
| `Ebr_part_name` | 16 bytes | Nombre |

**Estructura de lista enlazada:** Los EBRs forman una lista enlazada donde `Ebr_part_next` apunta al siguiente EBR.

### 2.4 SuperBlock

El SuperBlock contiene metadatos del sistema de archivos EXT2.

```go
type SuperBlock struct {
    S_filesystem_type   int32   // Tipo: 2 = EXT2
    S_inodes_count      int32   // Total de inodos creados
    S_blocks_count      int32   // Total de bloques creados
    S_free_blocks_count int32   // Bloques libres
    S_free_inodes_count int32   // Inodos libres
    S_mtime             float32 // Última fecha de montaje
    S_umtime            float32 // Última fecha de desmontaje
    S_mnt_count         int32   // Contador de montajes
    S_magic             int32   // Valor mágico: 0xEF53
    S_inode_s           int32   // Tamaño de cada inodo
    S_block_s           int32   // Tamaño de cada bloque
    S_first_ino         int32   // Primer inodo libre
    S_first_blo         int32   // Primer bloque libre
    S_bm_inode_start    int32   // Inicio del bitmap de inodos
    S_bm_block_start    int32   // Inicio del bitmap de bloques
    S_inode_start       int32   // Inicio del área de inodos
    S_block_start       int32   // Inicio del área de bloques
}
// Tamaño total: 68 bytes
```

**Ubicación en disco:** Inicio de la partición formateada

**Distribución del espacio en partición:**
```
┌──────────────┬─────────────┬──────────────┬─────────────┬─────────────┐
│  SuperBlock  │  BM Inodos  │  BM Bloques  │   Inodos    │   Bloques   │
│   (68 bytes) │   (n bytes) │  (3n bytes)  │ (n * 88 B)  │ (3n * 64 B) │
└──────────────┴─────────────┴──────────────┴─────────────┴─────────────┘
```

**Cálculo de n (número de inodos):**
```
n = floor((tamaño_partición - tamaño_superblock) / (4 + tamaño_inodo + 3*tamaño_bloque))
```

### 2.5 Inode

Los inodos almacenan metadatos de archivos y carpetas.

```go
type Inode struct {
    I_uid   int32      // ID de usuario propietario
    I_gid   int32      // ID de grupo propietario
    I_s     int32      // Tamaño del archivo en bytes
    I_atime float32    // Último acceso
    I_ctime float32    // Fecha de creación
    I_mtime float32    // Última modificación
    I_block [15]int32  // Punteros a bloques
    I_type  [1]byte    // '0' = carpeta, '1' = archivo
    I_perm  [3]byte    // Permisos (ej: "777")
}
```

| Campo | Tamaño | Descripción |
|-------|--------|-------------|
| `I_uid` | 4 bytes | ID del usuario propietario |
| `I_gid` | 4 bytes | ID del grupo propietario |
| `I_s` | 4 bytes | Tamaño del contenido |
| `I_atime` | 4 bytes | Tiempo de último acceso |
| `I_ctime` | 4 bytes | Tiempo de creación |
| `I_mtime` | 4 bytes | Tiempo de última modificación |
| `I_block` | 60 bytes | 15 punteros a bloques (12 directos + 3 indirectos) |
| `I_type` | 1 byte | Tipo: '0' carpeta, '1' archivo |
| `I_perm` | 3 bytes | Permisos UGO (User, Group, Others) |

**Sistema de punteros:**
- `I_block[0-11]`: Punteros directos
- `I_block[12]`: Puntero indirecto simple
- `I_block[13]`: Puntero indirecto doble
- `I_block[14]`: Puntero indirecto triple

### 2.6 Folderblock

Bloque que almacena el contenido de un directorio.

```go
type Folderblock struct {
    B_content [4]Foldercontent // 4 entradas de directorio
}

type Foldercontent struct {
    B_name  [12]byte // Nombre del archivo/carpeta
    B_inodo int32    // Número de inodo referenciado
}
```

| Campo | Tamaño | Descripción |
|-------|--------|-------------|
| `B_name` | 12 bytes | Nombre del elemento |
| `B_inodo` | 4 bytes | Índice del inodo (-1 si vacío) |

**Tamaño total del bloque:** 64 bytes (4 × 16 bytes)

**Entradas especiales:**
- `.` : Referencia al directorio actual
- `..` : Referencia al directorio padre

### 2.7 Fileblock

Bloque que almacena contenido de archivos.

```go
type Fileblock struct {
    B_content [64]byte // Contenido del archivo
}
```

**Tamaño:** 64 bytes de contenido por bloque

### 2.8 Diagrama de Estructuras en Disco

```
DISCO VIRTUAL (.mia)
┌─────────────────────────────────────────────────────────────────────────┐
│ MBR │ Partición 1 │ Partición 2 │ Partición 3 │ Partición 4 │ Libre    │
└─────────────────────────────────────────────────────────────────────────┘

PARTICIÓN FORMATEADA (EXT2)
┌──────────┬──────────┬──────────────┬─────────────────┬─────────────────┐
│SuperBlock│BM Inodos │ BM Bloques   │     Inodos      │     Bloques     │
│  68 B    │  n bytes │  3n bytes    │   n × 88 B      │   3n × 64 B     │
└──────────┴──────────┴──────────────┴─────────────────┴─────────────────┘

ESTRUCTURA DE DIRECTORIOS
                    ┌─────────────┐
                    │  Inodo 0    │ (/)
                    │  Tipo: '0'  │
                    └──────┬──────┘
                           │
              ┌────────────┼────────────┐
              ▼            ▼            ▼
        ┌──────────┐ ┌──────────┐ ┌──────────┐
        │ Bloque 0 │ │ Inodo 1  │ │ Inodo 2  │
        │(FolderBk)│ │users.txt │ │ /home    │
        └──────────┘ └──────────┘ └──────────┘
```

---

## 3. Descripción de los Comandos Implementados

### 3.1 Comandos de Administración de Discos

#### MKDISK - Crear Disco

Crea un nuevo disco virtual (archivo binario `.mia`).

**Sintaxis:**
```bash
mkdisk -size=<tamaño> [-unit=<K|M>] [-fit=<BF|FF|WF>]
```

**Parámetros:**

| Parámetro | Obligatorio | Valor por defecto | Descripción |
|-----------|-------------|-------------------|-------------|
| `-size` | Sí | - | Tamaño del disco (entero positivo) |
| `-unit` | No | M | Unidad: K (KB) o M (MB) |
| `-fit` | No | FF | Algoritmo: BF, FF, WF |

**Ejemplos:**
```bash
mkdisk -size=100 -unit=M
mkdisk -size=50 -unit=K -fit=BF
mkdisk -size=200
```

**Efectos internos:**
1. Crea archivo binario con nombre automático (VIDIC-X.mia)
2. Inicializa el archivo con bytes 0
3. Escribe estructura MBR al inicio del archivo
4. Inicializa 4 particiones vacías

---

#### RMDISK - Eliminar Disco

Elimina un disco virtual existente.

**Sintaxis:**
```bash
rmdisk -diskname="<nombre.mia>"
```

**Parámetros:**

| Parámetro | Obligatorio | Descripción |
|-----------|-------------|-------------|
| `-diskname` | Sí | Nombre del archivo de disco |

**Ejemplo:**
```bash
rmdisk -diskname="VIDIC-A.mia"
```

**Efectos internos:**
1. Desmonta todas las particiones del disco
2. Cierra sesión del usuario si está usando el disco
3. Elimina el archivo físico

---

### 3.2 Comandos de Administración de Particiones

#### FDISK - Crear Partición

Crea una nueva partición en un disco existente.

**Sintaxis:**
```bash
fdisk -size=<tamaño> -diskname="<disco>" -name="<nombre>" [-unit=<B|K|M>] [-type=<P|E|L>] [-fit=<BF|FF|WF>]
```

**Parámetros:**

| Parámetro | Obligatorio | Valor por defecto | Descripción |
|-----------|-------------|-------------------|-------------|
| `-size` | Sí | - | Tamaño de la partición |
| `-diskname` | Sí | - | Nombre del disco (.mia) |
| `-name` | Sí | - | Nombre de la partición |
| `-unit` | No | K | Unidad: B, K, M |
| `-type` | No | P | Tipo: P (primaria), E (extendida), L (lógica) |
| `-fit` | No | WF | Algoritmo de ajuste |

**Ejemplos:**
```bash
fdisk -size=50 -unit=M -diskname="VIDIC-A.mia" -name="Part1" -type=P
fdisk -size=100 -diskname="VIDIC-A.mia" -name="Extended" -type=E
fdisk -size=20 -diskname="VIDIC-A.mia" -name="Logical1" -type=L
```

**Efectos internos:**
- **Partición primaria:** Ocupa un slot en el MBR (máximo 4)
- **Partición extendida:** Solo puede haber una, crea EBR inicial
- **Partición lógica:** Se crea dentro de la extendida, encadenada por EBRs

---

#### MOUNT - Montar Partición

Monta una partición para hacerla accesible al sistema.

**Sintaxis:**
```bash
mount -diskname="<disco>" -name="<partición>"
```

**Parámetros:**

| Parámetro | Obligatorio | Descripción |
|-----------|-------------|-------------|
| `-diskname` | Sí | Nombre del disco |
| `-name` | Sí | Nombre de la partición a montar |

**Ejemplo:**
```bash
mount -diskname="VIDIC-A.mia" -name="Part1"
```

**Efectos internos:**
1. Genera ID único: `<carnet_hex><correlativo><letra_disco>` (ej: "5E1A")
2. Actualiza `Part_status` a '1' y asigna `Part_id`
3. Registra en mapa global `MountedPartitions`

---

#### MOUNTED - Listar Particiones Montadas

Muestra todas las particiones actualmente montadas.

**Sintaxis:**
```bash
mounted
```

**Ejemplo de salida:**
```
Mounted Partitions:
  ID: 5E1A -> Disk: VIDIC-A.mia
  ID: 5E1B -> Disk: VIDIC-B.mia
```

---

### 3.3 Comandos de Sistema de Archivos

#### MKFS - Formatear Partición

Formatea una partición montada con sistema de archivos EXT2.

**Sintaxis:**
```bash
mkfs -id=<id_partición> [-type=full]
```

**Parámetros:**

| Parámetro | Obligatorio | Valor por defecto | Descripción |
|-----------|-------------|-------------------|-------------|
| `-id` | Sí | - | ID de partición montada |
| `-type` | No | full | Tipo de formateo |

**Ejemplo:**
```bash
mkfs -id=5E1A -type=full
```

**Efectos internos:**
1. Calcula número de inodos (n) según tamaño de partición
2. Crea SuperBlock con metadatos del sistema
3. Inicializa bitmaps de inodos y bloques
4. Crea inodo raíz (/) y archivo `users.txt` con usuario root

**Contenido inicial de users.txt:**
```
1,G,root
1,U,root,root,123
```

---

### 3.4 Comandos de Sesión

#### LOGIN - Iniciar Sesión

Autentica un usuario en una partición montada.

**Sintaxis:**
```bash
login -user=<usuario> -pass=<contraseña> -id=<id_partición>
```

**Parámetros:**

| Parámetro | Obligatorio | Descripción |
|-----------|-------------|-------------|
| `-user` | Sí | Nombre de usuario |
| `-pass` | Sí | Contraseña |
| `-id` | Sí | ID de partición montada |

**Ejemplo:**
```bash
login -user=root -pass=123 -id=5E1A
```

**Efectos internos:**
1. Verifica que no haya sesión activa
2. Lee archivo `users.txt` de la partición
3. Valida credenciales
4. Establece `CurrentUser` en variables globales

---

#### LOGOUT - Cerrar Sesión

Cierra la sesión del usuario actual.

**Sintaxis:**
```bash
logout
```

**Efectos internos:**
- Limpia estructura `CurrentUser`

---

### 3.5 Comandos de Administración de Usuarios

#### MKGRP - Crear Grupo

Crea un nuevo grupo en el sistema. **Requiere usuario root.**

**Sintaxis:**
```bash
mkgrp -name="<nombre_grupo>"
```

**Parámetros:**

| Parámetro | Obligatorio | Restricciones |
|-----------|-------------|---------------|
| `-name` | Sí | Máximo 10 caracteres |

**Ejemplo:**
```bash
mkgrp -name="usuarios"
```

**Efectos internos:**
- Agrega línea a `users.txt`: `<GID>,G,<nombre>`

---

#### MKUSR - Crear Usuario

Crea un nuevo usuario. **Requiere usuario root.**

**Sintaxis:**
```bash
mkusr -user="<usuario>" -pass="<contraseña>" -grp="<grupo>"
```

**Parámetros:**

| Parámetro | Obligatorio | Restricciones |
|-----------|-------------|---------------|
| `-user` | Sí | Máximo 10 caracteres |
| `-pass` | Sí | Máximo 10 caracteres |
| `-grp` | Sí | Grupo existente |

**Ejemplo:**
```bash
mkusr -user="sebastian" -pass="abc123" -grp="usuarios"
```

**Efectos internos:**
- Agrega línea a `users.txt`: `<UID>,U,<grupo>,<usuario>,<contraseña>`

---

### 3.6 Comandos de Archivos y Directorios

#### MKDIR - Crear Directorio

Crea un nuevo directorio.

**Sintaxis:**
```bash
mkdir -path="<ruta>" [-p]
```

**Parámetros:**

| Parámetro | Obligatorio | Descripción |
|-----------|-------------|-------------|
| `-path` | Sí | Ruta del directorio a crear |
| `-p` | No | Crear directorios padres (no implementado) |

**Ejemplo:**
```bash
mkdir -path="/home/usuario/documentos"
```

**Efectos internos:**
1. Verifica permisos de escritura en directorio padre
2. Crea nuevo inodo tipo carpeta ('0')
3. Crea bloque de carpeta con entradas `.` y `..`
4. Actualiza bitmaps y SuperBlock

---

#### MKFILE - Crear Archivo

Crea un nuevo archivo con contenido generado.

**Sintaxis:**
```bash
mkfile -path="<ruta>" [-size=<tamaño>] [-r]
```

**Parámetros:**

| Parámetro | Obligatorio | Valor por defecto | Descripción |
|-----------|-------------|-------------------|-------------|
| `-path` | Sí | - | Ruta del archivo |
| `-size` | No | 0 | Tamaño en bytes |
| `-r` | No | false | Crear padres (no implementado) |

**Ejemplo:**
```bash
mkfile -path="/home/archivo.txt" -size=100
```

**Contenido generado:**
El archivo se llena con caracteres `0-9` repetidos hasta alcanzar el tamaño especificado.

**Efectos internos:**
1. Verifica permisos en directorio padre
2. Crea inodo tipo archivo ('1')
3. Divide contenido en bloques de 64 bytes
4. Actualiza estructuras

---

#### CAT - Mostrar Contenido

Muestra el contenido de uno o más archivos.

**Sintaxis:**
```bash
cat -file1="<ruta1>" [-file2="<ruta2>"] ...
```

**Ejemplo:**
```bash
cat -file1="/users.txt"
cat -file1="/doc1.txt" -file2="/doc2.txt"
```

**Efectos internos:**
- Lee bloques del inodo y concatena contenido
- Valida permisos de lectura

---

### 3.7 Comandos de Reportes

#### REP - Generar Reporte

Genera reportes gráficos usando Graphviz.

**Sintaxis:**
```bash
rep -name=<tipo> -namereport="<nombre>" -id=<id_partición>
```

**Parámetros:**

| Parámetro | Obligatorio | Descripción |
|-----------|-------------|-------------|
| `-name` | Sí | Tipo de reporte |
| `-namereport` | Sí | Nombre del archivo de salida |
| `-id` | Sí | ID de partición |

**Tipos de reportes disponibles:**

| Tipo | Descripción |
|------|-------------|
| `mbr` | Estructura del MBR y particiones |
| `disk` | Distribución del disco |
| `inode` | Tabla de inodos |
| `block` | Bloques utilizados |
| `bm_inode` | Bitmap de inodos |
| `bm_bloc` | Bitmap de bloques |
| `tree` | Árbol de directorios y archivos |
| `sb` | Información del SuperBlock |

**Ejemplos:**
```bash
rep -name=mbr -namereport="reporte_mbr" -id=5E1A
rep -name=tree -namereport="arbol" -id=5E1A
rep -name=disk -namereport="disco" -id=5E1A
```

**Salida:** Archivos `.png` en directorio `graphviz/<tipo>/`

---

### 3.8 Comandos Auxiliares

#### SHOW - Mostrar Información

Muestra información del disco actualmente seleccionado.

**Sintaxis:**
```bash
show
```

---

### 3.9 Comentarios

Las líneas que comienzan con `#` son tratadas como comentarios y se ignoran.

```bash
# Este es un comentario
mkdisk -size=100  # Esto también funciona como comentario
```

---

## Anexos

### A. Sistema de Permisos

Los permisos siguen el modelo Unix (UGO):

| Valor | Binario | Permisos |
|-------|---------|----------|
| 0 | 000 | --- (ninguno) |
| 1 | 001 | --x (ejecución) |
| 2 | 010 | -w- (escritura) |
| 3 | 011 | -wx |
| 4 | 100 | r-- (lectura) |
| 5 | 101 | r-x |
| 6 | 110 | rw- |
| 7 | 111 | rwx (todos) |

### B. Formato de users.txt

```
<GID>,G,<nombre_grupo>
<UID>,U,<grupo>,<usuario>,<contraseña>
```

**Ejemplo:**
```
1,G,root
1,U,root,root,123
2,G,usuarios
2,U,usuarios,sebastian,abc123
```

### C. Generación de ID de Partición

El ID se compone de:
- **2 caracteres hex**: Últimos 2 dígitos del carnet en hexadecimal (94 → "5E")
- **1 dígito**: Índice de partición + 1
- **1 letra**: Identificador del disco (A, B, C...)

**Ejemplo:** `5E1A` = Carnet 94, Partición 1, Disco A
