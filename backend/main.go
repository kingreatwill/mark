package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	git "github.com/go-git/go-git/v5"
)

type entry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	IsDir   bool   `json:"isDir"`
	Size    int64  `json:"size"`
	ModTime string `json:"modTime"`
}

type listResponse struct {
	Path    string  `json:"path"`
	Entries []entry `json:"entries"`
}

type searchMatch struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Size    int64  `json:"size"`
	ModTime string `json:"modTime"`
	Snippet string `json:"snippet,omitempty"`
}

type searchResponse struct {
	Path    string        `json:"path"`
	Query   string        `json:"query"`
	Mode    string        `json:"mode"`
	Matches []searchMatch `json:"matches"`
}

type gitInfo struct {
	Available  bool   `json:"available"`
	CommitHash string `json:"commitHash,omitempty"`
	Author     string `json:"author,omitempty"`
	Date       string `json:"date,omitempty"`
	Summary    string `json:"summary,omitempty"`
	Status     string `json:"status,omitempty"`
}

func main() {
	addr := getenv("MARK_ADDR", ":8080")
	baseDir := getenv("MARK_FILES_DIR", "./files")
	excludePatterns := compileExcludePatterns(getenv("MARK_EXCLUDE_REGEX", ""))
	hideDot := !parseBool(getenv("MARK_SHOW_DOT", ""))
	staticDir := strings.TrimSpace(getenv("MARK_STATIC_DIR", ""))

	absBase, err := filepath.Abs(baseDir)
	if err != nil {
		log.Fatalf("resolve base dir: %v", err)
	}

	if err := os.MkdirAll(absBase, 0o755); err != nil {
		log.Fatalf("ensure base dir: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/list", withCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		dirPath, err := sanitizePath(r.URL.Query().Get("path"), absBase)
		if err != nil {
			http.Error(w, "invalid path", http.StatusBadRequest)
			return
		}

		entries, err := readDir(absBase, dirPath, excludePatterns, hideDot)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				http.Error(w, "path not found", http.StatusNotFound)
				return
			}
			http.Error(w, "failed to read directory", http.StatusInternalServerError)
			return
		}

		resp := listResponse{
			Path:    dirPath,
			Entries: entries,
		}

		writeJSON(w, resp)
	}))

	mux.HandleFunc("/api/file", withCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		filePath, err := sanitizePath(r.URL.Query().Get("path"), absBase)
		if err != nil {
			http.Error(w, "invalid path", http.StatusBadRequest)
			return
		}

		fullPath := filepath.Join(absBase, filePath)
		stat, err := os.Stat(fullPath)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				http.Error(w, "file not found", http.StatusNotFound)
				return
			}
			http.Error(w, "failed to read file", http.StatusInternalServerError)
			return
		}
		if stat.IsDir() {
			http.Error(w, "path is a directory", http.StatusBadRequest)
			return
		}

		f, err := os.Open(fullPath)
		if err != nil {
			http.Error(w, "failed to open file", http.StatusInternalServerError)
			return
		}
		defer f.Close()

		ext := strings.ToLower(filepath.Ext(stat.Name()))
		if contentType := mime.TypeByExtension(ext); contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}

		http.ServeContent(w, r, stat.Name(), stat.ModTime(), f)
	}))

	mux.HandleFunc("/api/stat", withCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		filePath, err := sanitizePath(r.URL.Query().Get("path"), absBase)
		if err != nil {
			http.Error(w, "invalid path", http.StatusBadRequest)
			return
		}
		if filePath == "" {
			http.Error(w, "invalid path", http.StatusBadRequest)
			return
		}
		if isExcludedPath(filePath, excludePatterns, hideDot) {
			http.Error(w, "path not found", http.StatusNotFound)
			return
		}

		entryInfo, err := getEntryInfo(absBase, filePath)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				http.Error(w, "path not found", http.StatusNotFound)
				return
			}
			http.Error(w, "failed to read path", http.StatusInternalServerError)
			return
		}

		writeJSON(w, entryInfo)
	}))

	mux.HandleFunc("/api/download", withCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		filePath, err := sanitizePath(r.URL.Query().Get("path"), absBase)
		if err != nil {
			http.Error(w, "invalid path", http.StatusBadRequest)
			return
		}

		fullPath := filepath.Join(absBase, filePath)
		stat, err := os.Stat(fullPath)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				http.Error(w, "file not found", http.StatusNotFound)
				return
			}
			http.Error(w, "failed to read file", http.StatusInternalServerError)
			return
		}
		if stat.IsDir() {
			http.Error(w, "path is a directory", http.StatusBadRequest)
			return
		}

		f, err := os.Open(fullPath)
		if err != nil {
			http.Error(w, "failed to open file", http.StatusInternalServerError)
			return
		}
		defer f.Close()

		ext := strings.ToLower(filepath.Ext(stat.Name()))
		if contentType := mime.TypeByExtension(ext); contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", stat.Name()))

		http.ServeContent(w, r, stat.Name(), stat.ModTime(), f)
	}))

	mux.HandleFunc("/api/search", withCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		query := strings.TrimSpace(r.URL.Query().Get("query"))
		if query == "" {
			writeJSON(w, searchResponse{Path: "", Query: "", Mode: "", Matches: []searchMatch{}})
			return
		}

		dirPath, err := sanitizePath(r.URL.Query().Get("path"), absBase)
		if err != nil {
			http.Error(w, "invalid path", http.StatusBadRequest)
			return
		}

		mode := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("mode")))
		if mode == "" {
			mode = "name"
		}
		if mode != "name" && mode != "content" && mode != "both" {
			http.Error(w, "invalid mode", http.StatusBadRequest)
			return
		}

		useRegex := parseBool(r.URL.Query().Get("regex"))
		var compiledRegex *regexp.Regexp
		if useRegex {
			compiled, err := regexp.Compile("(?i)" + query)
			if err != nil {
				http.Error(w, "invalid regex", http.StatusBadRequest)
				return
			}
			compiledRegex = compiled
		}

		limit := 200
		if rawLimit := strings.TrimSpace(r.URL.Query().Get("limit")); rawLimit != "" {
			if parsed, err := strconv.Atoi(rawLimit); err == nil && parsed > 0 {
				limit = parsed
			}
		}

		matches, err := searchFiles(absBase, dirPath, query, mode, limit, excludePatterns, hideDot, compiledRegex)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				http.Error(w, "path not found", http.StatusNotFound)
				return
			}
			http.Error(w, "failed to search files", http.StatusInternalServerError)
			return
		}

		writeJSON(w, searchResponse{
			Path:    dirPath,
			Query:   query,
			Mode:    mode,
			Matches: matches,
		})
	}))

	mux.HandleFunc("/api/git", withCORS(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		filePath, err := sanitizePath(r.URL.Query().Get("path"), absBase)
		if err != nil {
			http.Error(w, "invalid path", http.StatusBadRequest)
			return
		}

		info, err := getGitInfo(absBase, filePath)
		if err != nil {
			http.Error(w, "failed to read git info", http.StatusInternalServerError)
			return
		}

		writeJSON(w, info)
	}))

	if staticDir != "" {
		if absStatic, err := filepath.Abs(staticDir); err == nil {
			if err := addStaticHandler(mux, absStatic); err != nil {
				log.Printf("static disabled: %v", err)
			} else {
				log.Printf("static dir: %s", absStatic)
			}
		}
	}

	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	if len(excludePatterns) > 0 {
		log.Printf("exclude patterns: %d", len(excludePatterns))
	}
	log.Printf("file server base: %s", absBase)
	log.Printf("listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func getEntryInfo(baseDir, filePath string) (entry, error) {
	fullPath := filepath.Join(baseDir, filePath)
	stat, err := os.Stat(fullPath)
	if err != nil {
		return entry{}, err
	}
	return entry{
		Name:    stat.Name(),
		Path:    filepath.ToSlash(filePath),
		IsDir:   stat.IsDir(),
		Size:    stat.Size(),
		ModTime: stat.ModTime().UTC().Format(time.RFC3339),
	}, nil
}

func addStaticHandler(mux *http.ServeMux, staticDir string) error {
	info, err := os.Stat(staticDir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("static dir is not a directory")
	}

	fileSystem := http.Dir(staticDir)
	fileServer := http.FileServer(fileSystem)
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		path := r.URL.Path
		if path == "/" {
			r.URL.Path = "/index.html"
			fileServer.ServeHTTP(w, r)
			return
		}
		f, err := fileSystem.Open(path)
		if err != nil {
			r.URL.Path = "/index.html"
			fileServer.ServeHTTP(w, r)
			return
		}
		defer f.Close()
		stat, err := f.Stat()
		if err == nil && stat.IsDir() {
			r.URL.Path = strings.TrimSuffix(path, "/") + "/index.html"
			fileServer.ServeHTTP(w, r)
			return
		}
		fileServer.ServeHTTP(w, r)
	}))

	return nil
}

func readDir(baseDir, dirPath string, excludePatterns []*regexp.Regexp, hideDot bool) ([]entry, error) {
	fullPath := filepath.Join(baseDir, dirPath)
	items, err := os.ReadDir(fullPath)
	if err != nil {
		return nil, err
	}

	entries := make([]entry, 0, len(items))
	for _, item := range items {
		info, err := item.Info()
		if err != nil {
			continue
		}

		itemPath := filepath.ToSlash(filepath.Join(dirPath, item.Name()))
		if isExcludedPath(itemPath, excludePatterns, hideDot) {
			continue
		}

		entries = append(entries, entry{
			Name:    item.Name(),
			Path:    itemPath,
			IsDir:   item.IsDir(),
			Size:    info.Size(),
			ModTime: info.ModTime().UTC().Format(time.RFC3339),
		})
	}

	return entries, nil
}

func searchFiles(baseDir, dirPath, query, mode string, limit int, excludePatterns []*regexp.Regexp, hideDot bool, compiledRegex *regexp.Regexp) ([]searchMatch, error) {
	root := filepath.Join(baseDir, dirPath)
	lowerQuery := strings.ToLower(query)
	matches := make([]searchMatch, 0, 32)

	err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relPath, err := filepath.Rel(baseDir, path)
		if err != nil {
			return nil
		}
		relPath = filepath.ToSlash(relPath)

		if d.IsDir() {
			if relPath != "." && isExcludedPath(relPath, excludePatterns, hideDot) {
				return filepath.SkipDir
			}
			return nil
		}

		if isExcludedPath(relPath, excludePatterns, hideDot) {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}

		nameMatch := false
		contentMatch := false
		snippet := ""

		if mode == "name" || mode == "both" {
			if compiledRegex != nil {
				nameMatch = compiledRegex.MatchString(d.Name())
			} else if strings.Contains(strings.ToLower(d.Name()), lowerQuery) {
				nameMatch = true
			}
		}

		if (mode == "content" || mode == "both") && !info.IsDir() {
			match, foundSnippet, err := fileContains(path, lowerQuery, compiledRegex)
			if err == nil && match {
				contentMatch = true
				snippet = foundSnippet
			}
		}

		if nameMatch || contentMatch {
			matches = append(matches, searchMatch{
				Name:    d.Name(),
				Path:    relPath,
				Size:    info.Size(),
				ModTime: info.ModTime().UTC().Format(time.RFC3339),
				Snippet: snippet,
			})
		}

		if len(matches) >= limit {
			return io.EOF
		}
		return nil
	})

	if errors.Is(err, io.EOF) {
		return matches, nil
	}
	return matches, err
}

const maxContentSize = 2 * 1024 * 1024

func fileContains(path string, lowerQuery string, compiledRegex *regexp.Regexp) (bool, string, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, "", err
	}
	defer f.Close()

	limited := io.LimitReader(f, maxContentSize+1)
	content, err := io.ReadAll(limited)
	if err != nil {
		return false, "", err
	}
	if int64(len(content)) > maxContentSize {
		return false, "", nil
	}
	if looksBinary(content) {
		return false, "", nil
	}

	text := string(content)
	idx := -1
	matchLen := 0
	if compiledRegex != nil {
		loc := compiledRegex.FindStringIndex(text)
		if loc == nil {
			return false, "", nil
		}
		idx = loc[0]
		matchLen = loc[1] - loc[0]
	} else {
		lowerText := strings.ToLower(text)
		idx = strings.Index(lowerText, lowerQuery)
		if idx == -1 {
			return false, "", nil
		}
		matchLen = len(lowerQuery)
	}

	start := idx - 60
	if start < 0 {
		start = 0
	}
	end := idx + matchLen + 60
	if end > len(text) {
		end = len(text)
	}
	snippet := strings.ReplaceAll(text[start:end], "\n", " ")
	snippet = strings.Join(strings.Fields(snippet), " ")
	return true, snippet, nil
}

func looksBinary(content []byte) bool {
	for _, b := range content {
		if b == 0 {
			return true
		}
	}
	return false
}

func compileExcludePatterns(raw string) []*regexp.Regexp {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';'
	})
	patterns := make([]*regexp.Regexp, 0, len(parts))
	for _, part := range parts {
		pattern := strings.TrimSpace(part)
		if pattern == "" {
			continue
		}
		compiled, err := regexp.Compile(pattern)
		if err != nil {
			log.Printf("invalid exclude pattern: %s", pattern)
			continue
		}
		patterns = append(patterns, compiled)
	}
	return patterns
}

func isExcludedPath(path string, patterns []*regexp.Regexp, hideDot bool) bool {
	clean := strings.TrimPrefix(filepath.ToSlash(path), "./")
	if hideDot && hasHiddenSegment(clean) {
		return true
	}
	if len(patterns) == 0 {
		return false
	}
	for _, re := range patterns {
		if re.MatchString(clean) {
			return true
		}
	}
	return false
}

func hasHiddenSegment(path string) bool {
	parts := strings.Split(path, "/")
	for _, part := range parts {
		if strings.HasPrefix(part, ".") && part != "." && part != ".." {
			return true
		}
	}
	return false
}

func parseBool(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "y", "on":
		return true
	default:
		return false
	}
}

func getGitInfo(baseDir, filePath string) (gitInfo, error) {
	info := gitInfo{Available: false}
	if filePath == "" {
		return info, nil
	}

	if hasGitBinary() {
		cmdInfo, ok := getGitInfoByCommand(baseDir, filePath)
		if ok {
			return cmdInfo, nil
		}
	}

	gitRoot, err := findGitRoot(baseDir)
	if err != nil || gitRoot == "" {
		return info, nil
	}
	info.Available = true

	repo, err := git.PlainOpenWithOptions(gitRoot, &git.PlainOpenOptions{
		DetectDotGit: true,
	})
	if err != nil {
		return info, nil
	}

	absFile := filepath.Join(baseDir, filePath)
	relPath, err := filepath.Rel(gitRoot, absFile)
	if err != nil {
		return info, nil
	}
	relPath = filepath.ToSlash(relPath)

	iter, err := repo.Log(&git.LogOptions{FileName: &relPath})
	if err == nil {
		if commit, err := iter.Next(); err == nil {
			info.CommitHash = commit.Hash.String()
			info.Author = strings.TrimSpace(commit.Author.Name)
			info.Date = commit.Author.When.UTC().Format(time.RFC3339)
			info.Summary = firstLine(commit.Message)
		}
		iter.Close()
	}

	if worktree, err := repo.Worktree(); err == nil {
		if gitStatus, err := worktree.Status(); err == nil {
			if entry, ok := gitStatus[relPath]; ok {
				info.Status = mapGitStatus(entry)
			} else {
				info.Status = "clean"
			}
		}
	}

	return info, nil
}

func hasGitBinary() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

func getGitInfoByCommand(baseDir, filePath string) (gitInfo, bool) {
	info := gitInfo{Available: false}

	if _, err := exec.Command("git", "-C", baseDir, "rev-parse", "--show-toplevel").Output(); err != nil {
		return info, false
	}
	info.Available = true

	logOutput, err := exec.Command("git", "-C", baseDir, "log", "-1", "--pretty=format:%H%n%an%n%ad%n%s", "--", filePath).Output()
	if err == nil {
		lines := strings.SplitN(string(logOutput), "\n", 4)
		if len(lines) > 0 {
			info.CommitHash = strings.TrimSpace(lines[0])
		}
		if len(lines) > 1 {
			info.Author = strings.TrimSpace(lines[1])
		}
		if len(lines) > 2 {
			info.Date = strings.TrimSpace(lines[2])
		}
		if len(lines) > 3 {
			info.Summary = strings.TrimSpace(lines[3])
		}
	}

	statusOutput, err := exec.Command("git", "-C", baseDir, "status", "--porcelain", "--", filePath).Output()
	if err == nil {
		info.Status = parseGitStatus(string(statusOutput))
	}

	return info, true
}

func parseGitStatus(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "clean"
	}
	code := ""
	if len(trimmed) >= 2 {
		code = trimmed[:2]
	}
	switch strings.TrimSpace(code) {
	case "M":
		return "modified"
	case "A":
		return "added"
	case "D":
		return "deleted"
	case "R":
		return "renamed"
	case "C":
		return "copied"
	case "??":
		return "untracked"
	default:
		return "changed"
	}
}

func findGitRoot(startDir string) (string, error) {
	dir := startDir
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", nil
		}
		dir = parent
	}
}

func mapGitStatus(entry *git.FileStatus) string {
	if entry == nil {
		return "clean"
	}
	if entry.Staging == git.Unmodified && entry.Worktree == git.Unmodified {
		return "clean"
	}
	if entry.Staging == git.Untracked || entry.Worktree == git.Untracked {
		return "untracked"
	}
	if entry.Staging == git.Added || entry.Worktree == git.Added {
		return "added"
	}
	if entry.Staging == git.Deleted || entry.Worktree == git.Deleted {
		return "deleted"
	}
	if entry.Staging == git.Modified || entry.Worktree == git.Modified {
		return "modified"
	}
	if entry.Staging == git.Renamed || entry.Worktree == git.Renamed {
		return "renamed"
	}
	if entry.Staging == git.Copied || entry.Worktree == git.Copied {
		return "copied"
	}
	return "changed"
}

func firstLine(message string) string {
	if message == "" {
		return ""
	}
	lines := strings.SplitN(message, "\n", 2)
	return strings.TrimSpace(lines[0])
}
func sanitizePath(rawPath string, baseDir string) (string, error) {
	if rawPath == "" || rawPath == "/" {
		return "", nil
	}

	if strings.Contains(rawPath, "\x00") {
		return "", errors.New("invalid path")
	}

	cleaned := filepath.Clean(rawPath)
	if filepath.IsAbs(cleaned) {
		return "", errors.New("absolute path not allowed")
	}
	if strings.HasPrefix(cleaned, "..") {
		return "", errors.New("path traversal not allowed")
	}

	full := filepath.Join(baseDir, cleaned)
	if !strings.HasPrefix(full, baseDir) {
		return "", errors.New("invalid path")
	}

	return cleaned, nil
}

func writeJSON(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(payload); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

func withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next(w, r)
	}
}

func getenv(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}
