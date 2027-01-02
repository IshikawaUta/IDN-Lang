package stdlib

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/IshikawaUta/IDN-Lang/object"
)

const (
	maxHTTPResponseSize = 64 * 1024 * 1024
	maxHTTPRequestSize  = 16 * 1024 * 1024
)

const (
	defaultHTTPReadHeaderTimeout = 5 * time.Second
	defaultHTTPReadTimeout       = 15 * time.Second
	defaultHTTPWriteTimeout      = 30 * time.Second
	defaultHTTPIdleTimeout       = 60 * time.Second
)

func newHTTPServer(port int, handler http.Handler, header, read, write, idle time.Duration) *http.Server {
	return &http.Server{ //nolint:gosec // server skeleton untuk program IDN
		Addr:              fmt.Sprintf(":%d", port),
		Handler:           handler,
		ReadHeaderTimeout: header,
		ReadTimeout:       read,
		WriteTimeout:      write,
		IdleTimeout:       idle,
	}
}

var errTooLarge = errors.New("ukuran data melebihi batas")

func readLimited(reader io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errTooLarge
	}
	return data, nil
}

func newHTTPModule(cfg Config) *object.Modul { //nolint:gocritic // nilai Config digunakan modul
	timeoutValue := func(name string, args []object.Value, index int) (time.Duration, error) {
		if len(args) <= index {
			return 10 * time.Second, nil
		}
		seconds, err := angkaArg(name, args, index)
		if err != nil {
			return 0, err
		}
		if seconds <= 0 || seconds != seconds || seconds > 1e9 {
			return 0, fmt.Errorf("argumen ke-%d fungsi '%s' harus berupa timeout positif", index+1, name)
		}
		return time.Duration(seconds * float64(time.Second)), nil
	}
	doRequest := func(name, method, url, body string, timeout time.Duration) (object.Value, error) {
		request, err := http.NewRequest(method, url, strings.NewReader(body))
		if err != nil {
			return nil, fmt.Errorf("permintaan HTTP tidak valid: %w", err)
		}
		if body != "" {
			request.Header.Set("Content-Type", "text/plain; charset=utf-8")
		}
		client := &http.Client{Timeout: timeout}
		var response *http.Response
		var data []byte
		var requestErr, readErr error
		_ = unlocked(cfg, func() error {
			response, requestErr = client.Do(request) //nolint:bodyclose // body ditutup eksplisit di bawah
			if requestErr != nil {
				return nil
			}
			data, readErr = readLimited(response.Body, maxHTTPResponseSize)
			closeErr := response.Body.Close()
			if readErr == nil && closeErr != nil {
				readErr = closeErr
			}
			return nil
		})
		if requestErr != nil {
			return nil, fmt.Errorf("permintaan HTTP gagal: %w", requestErr)
		}
		if readErr != nil {
			if errors.Is(readErr, errTooLarge) {
				return nil, fmt.Errorf("respons HTTP terlalu besar (maksimum %d MiB)", maxHTTPResponseSize/(1024*1024))
			}
			return nil, fmt.Errorf("gagal membaca respons HTTP: %w", readErr)
		}
		peta := object.NewPeta()
		_ = peta.Set(object.Teks("status"), object.Bulat(int64(response.StatusCode)))
		_ = peta.Set(object.Teks("isi"), object.Teks(string(data)))
		return peta, nil
	}
	exports := map[string]object.Value{
		"get": builtin("get", func(args []object.Value) (object.Value, error) {
			if len(args) < 1 || len(args) > 2 {
				return nil, fmt.Errorf("fungsi 'get' membutuhkan 1 atau 2 argumen, tetapi diberikan %d", len(args))
			}
			url, err := teksArg("get", args, 0)
			if err != nil {
				return nil, err
			}
			timeout, err := timeoutValue("get", args, 1)
			if err != nil {
				return nil, err
			}
			if !cfg.allowJaringan() {
				return nil, deny("jaringan")
			}
			return doRequest("get", http.MethodGet, url, "", timeout)
		}),
		"post": builtin("post", func(args []object.Value) (object.Value, error) {
			if len(args) < 2 || len(args) > 3 {
				return nil, fmt.Errorf("fungsi 'post' membutuhkan 2 atau 3 argumen, tetapi diberikan %d", len(args))
			}
			url, err := teksArg("post", args, 0)
			if err != nil {
				return nil, err
			}
			body, err := teksArg("post", args, 1)
			if err != nil {
				return nil, err
			}
			timeout, err := timeoutValue("post", args, 2)
			if err != nil {
				return nil, err
			}
			if !cfg.allowJaringan() {
				return nil, deny("jaringan")
			}
			return doRequest("post", http.MethodPost, url, body, timeout)
		}),
		"server": builtin("server", func(args []object.Value) (object.Value, error) {
			if err := arity("server", args, 2); err != nil {
				return nil, err
			}
			port, err := integerArg("server", args, 0)
			if err != nil {
				return nil, err
			}
			if port < 0 || port > 65535 {
				return nil, errors.New("port server harus berada di rentang 0..65535")
			}
			handler, err := callableArg("server", args, 1)
			if err != nil {
				return nil, err
			}
			callback := cfg.Handler
			if callback == nil {
				callback = cfg.Call
			}
			if callback == nil {
				return nil, errors.New("callback fungsi tidak tersedia")
			}
			if !cfg.allowJaringan() {
				return nil, deny("jaringan")
			}
			mux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, readErr := readLimited(r.Body, maxHTTPRequestSize)
				if errors.Is(readErr, errTooLarge) {
					http.Error(w, fmt.Sprintf("isi permintaan terlalu besar (maksimum %d MiB)", maxHTTPRequestSize/(1024*1024)), http.StatusRequestEntityTooLarge)
					return
				}
				if readErr != nil {
					http.Error(w, "gagal membaca permintaan", http.StatusBadRequest)
					return
				}
				requestPeta := object.NewPeta()
				_ = requestPeta.Set(object.Teks("metode"), object.Teks(r.Method))
				_ = requestPeta.Set(object.Teks("path"), object.Teks(r.URL.Path))
				_ = requestPeta.Set(object.Teks("isi"), object.Teks(string(body)))
				result, callErr := callback(handler, []object.Value{requestPeta})
				if callErr != nil {
					http.Error(w, callErr.Error(), http.StatusInternalServerError)
					return
				}
				status := http.StatusOK
				responseBody := ""
				switch value := result.(type) {
				case object.Teks:
					responseBody = string(value)
				case *object.Peta:
					if statusValue, ok, getErr := value.Get(object.Teks("status")); getErr == nil && ok {
						number, ok := statusValue.(object.Bulat)
						if !ok || number < 100 || number > 599 {
							http.Error(w, "status respons tidak valid", http.StatusInternalServerError)
							return
						}
						status = int(number)
					}
					if bodyValue, ok, getErr := value.Get(object.Teks("isi")); getErr == nil && ok {
						text, ok := bodyValue.(object.Teks)
						if !ok {
							http.Error(w, "isi respons harus bertipe Teks", http.StatusInternalServerError)
							return
						}
						responseBody = string(text)
					}
				default:
					http.Error(w, "handler harus mengembalikan Teks atau Peta", http.StatusInternalServerError)
					return
				}
				w.WriteHeader(status)
				_, _ = io.WriteString(w, responseBody)
			})
			server := newHTTPServer(port, mux, defaultHTTPReadHeaderTimeout, defaultHTTPReadTimeout, defaultHTTPWriteTimeout, defaultHTTPIdleTimeout)
			var serveErr error
			_ = unlocked(cfg, func() error {
				serveErr = server.ListenAndServe()
				return nil
			})
			if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
				return nil, fmt.Errorf("server HTTP gagal: %w", serveErr)
			}
			return object.Kosong{}, nil
		}),
	}
	return object.NewModul("http", exports)
}
