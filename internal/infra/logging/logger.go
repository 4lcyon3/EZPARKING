// Package logging escribe un registro técnico en JSON por línea, con rotación
// por tamaño y por sesión, y retención acotada.
//
// Reglas que gobiernan los archivos:
//   - El archivo de la sesión en curso se llama siempre latest.log.
//   - Al arrancar, el latest.log anterior se renombra con marca de tiempo:
//     cada ejecución deja su propio archivo y nada se sobrescribe.
//   - Se conservan como mucho Keep archivos en total (latest incluido).
//
// Todos los métodos toleran un receptor nil: si el registro no pudo crearse en
// el arranque, la aplicación sigue funcionando y el informe queda vacío en
// lugar de romper. Un fallo al registrar nunca interrumpe la operación.
package logging

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/4lcyon3/ezparking/internal/domain/ports"
)

const (
	activeName = "latest.log"
	rotatedPre = "ezparking-"
	rotatedSuf = ".log"
)

type Options struct {
	MaxBytes int64
	Keep     int // total de archivos conservados, latest.log incluido
	MinLevel string
}

func (o Options) withDefaults() Options {
	if o.MaxBytes <= 0 {
		o.MaxBytes = 2 << 20 // 2 MB por archivo
	}
	if o.Keep <= 1 {
		o.Keep = 5
	}
	if o.MinLevel == "" {
		o.MinLevel = "INFO"
	}
	return o
}

var levelRank = map[string]int{"DEBUG": 0, "INFO": 1, "WARN": 2, "ERROR": 3}

type Logger struct {
	dir string
	opt Options

	mu   sync.Mutex
	file *os.File
	size int64
}

func New(dir string, opt Options) (*Logger, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	l := &Logger{dir: dir, opt: opt.withDefaults()}

	// Límite de sesión: lo escrito antes pertenece a una ejecución anterior y
	// se conserva aparte. Sin esto, latest.log mezclaría sesiones y crecería
	// sin cota hasta el primer desborde por tamaño.
	if fi, err := os.Stat(l.activePath()); err == nil && fi.Size() > 0 {
		if err := l.rotateClosed(); err != nil {
			return nil, err
		}
	}
	if err := l.open(); err != nil {
		return nil, err
	}
	return l, nil
}

var _ ports.LogSink = (*Logger)(nil)

func (l *Logger) Dir() string {
	if l == nil {
		return ""
	}
	return l.dir
}

func (l *Logger) activePath() string { return filepath.Join(l.dir, activeName) }

func (l *Logger) open() error {
	f, err := os.OpenFile(l.activePath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	fi, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	l.file, l.size = f, fi.Size()
	return nil
}

// Write es tolerante a fallos y a receptor nil: el registro nunca debe
// interrumpir la operación que lo provoca.
func (l *Logger) Write(e ports.LogEntry) {
	if l == nil {
		return
	}
	if levelRank[strings.ToUpper(e.Level)] < levelRank[l.opt.MinLevel] {
		return
	}
	if e.At.IsZero() {
		e.At = time.Now().UTC()
	}
	e.At = e.At.UTC()
	e.Level = strings.ToUpper(e.Level)

	b, err := json.Marshal(e)
	if err != nil {
		return
	}
	b = append(b, '\n')

	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		if err := l.open(); err != nil {
			return
		}
	}
	if l.size+int64(len(b)) > l.opt.MaxBytes {
		l.rotate()
	}
	n, err := l.file.Write(b)
	if err != nil {
		return
	}
	l.size += int64(n)
}

// rotate cierra el activo, lo archiva y abre uno nuevo. Mutex tomado.
func (l *Logger) rotate() {
	if l.file != nil {
		_ = l.file.Close()
		l.file = nil
	}
	_ = l.rotateClosed()
	_ = l.open()
}

// rotateClosed archiva latest.log sin necesidad de tenerlo abierto.
func (l *Logger) rotateClosed() error {
	if _, err := os.Stat(l.activePath()); err != nil {
		return nil // nada que archivar
	}
	name := l.freeRotatedName()
	if err := os.Rename(l.activePath(), filepath.Join(l.dir, name)); err != nil {
		return err
	}
	l.prune()
	return nil
}

// freeRotatedName evita pisar un archivo si dos rotaciones caen en el mismo
// milisegundo (reinicios muy rápidos).
func (l *Logger) freeRotatedName() string {
	stamp := time.Now().UTC().Format("20060102-150405.000")
	name := rotatedPre + stamp + rotatedSuf
	for i := 1; ; i++ {
		if _, err := os.Stat(filepath.Join(l.dir, name)); os.IsNotExist(err) {
			return name
		}
		name = fmt.Sprintf("%s%s-%d%s", rotatedPre, stamp, i, rotatedSuf)
	}
}

// prune deja como mucho Keep-1 archivos archivados: con latest.log suman Keep.
func (l *Logger) prune() {
	files, err := l.rotated()
	if err != nil {
		return
	}
	maxRotated := l.opt.Keep - 1
	if maxRotated < 0 {
		maxRotated = 0
	}
	if len(files) <= maxRotated {
		return
	}
	for _, f := range files[maxRotated:] {
		_ = os.Remove(filepath.Join(l.dir, f.Name))
	}
}

func (l *Logger) rotated() ([]ports.LogFile, error) {
	entries, err := os.ReadDir(l.dir)
	if err != nil {
		return nil, err
	}
	out := make([]ports.LogFile, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), rotatedPre) || !strings.HasSuffix(e.Name(), rotatedSuf) {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, ports.LogFile{Name: e.Name(), SizeBytes: fi.Size(), Modified: fi.ModTime().UTC()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Modified.After(out[j].Modified) })
	return out, nil
}

func (l *Logger) Close() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return nil
	}
	err := l.file.Close()
	l.file = nil
	return err
}

// allFiles pone latest.log primero: es lo más reciente y lo primero que debe
// leerse para no cargar historial de más.
func (l *Logger) allFiles() ([]ports.LogFile, error) {
	files, err := l.rotated()
	if err != nil {
		return nil, err
	}
	if fi, err := os.Stat(l.activePath()); err == nil {
		files = append([]ports.LogFile{{
			Name: activeName, SizeBytes: fi.Size(), Modified: fi.ModTime().UTC(),
		}}, files...)
	}
	return files, nil
}

// Read devuelve las entradas más recientes primero. Lee del archivo más nuevo
// hacia atrás y se detiene en cuanto tiene suficientes: nunca carga el
// historial completo en memoria.
func (l *Logger) Read(f ports.LogFilter) ([]ports.LogEntry, error) {
	if l == nil {
		return []ports.LogEntry{}, nil
	}
	limit := f.Limit
	if limit <= 0 {
		limit = 200
	}
	if limit > 5000 {
		limit = 5000
	}
	files, err := l.allFiles()
	if err != nil {
		return nil, err
	}

	want := strings.ToUpper(strings.TrimSpace(f.Level))
	q := strings.ToLower(strings.TrimSpace(f.Query))
	out := make([]ports.LogEntry, 0, limit)

	for _, file := range files {
		rows, err := l.readFile(filepath.Join(l.dir, file.Name), want, q)
		if err != nil {
			continue // un archivo ilegible no debe impedir leer los demás
		}
		out = append(out, rows...)
		if len(out) >= limit*2 {
			break
		}
	}

	sort.SliceStable(out, func(i, j int) bool { return out[i].At.After(out[j].At) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (l *Logger) readFile(path, wantLevel, query string) ([]ports.LogEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	out := make([]ports.LogEntry, 0, 128)
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var e ports.LogEntry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			continue // una línea truncada por un cierre abrupto se descarta
		}
		if wantLevel != "" && e.Level != wantLevel {
			continue
		}
		if query != "" {
			hay := strings.ToLower(e.Message + " " + e.Code + " " + e.Source)
			if !strings.Contains(hay, query) {
				continue
			}
		}
		out = append(out, e)
	}
	return out, sc.Err()
}

func (l *Logger) Stats() (ports.LogStats, error) {
	if l == nil {
		return ports.LogStats{Counts: map[string]int{}, Files: []ports.LogFile{}}, nil
	}
	files, err := l.allFiles()
	if err != nil {
		return ports.LogStats{}, err
	}
	st := ports.LogStats{Dir: l.dir, Files: files, Counts: map[string]int{}}
	for _, f := range files {
		st.TotalBytes += f.SizeBytes
	}
	rows, err := l.Read(ports.LogFilter{Limit: 2000})
	if err != nil {
		return st, err
	}
	for _, e := range rows {
		st.Counts[e.Level]++
		if e.At.After(st.LastAt) {
			st.LastAt = e.At
		}
	}
	return st, nil
}
