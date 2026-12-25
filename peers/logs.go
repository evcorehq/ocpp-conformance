package peers

import (
	"crypto/subtle"
	"io"
	"net/http"
	"net/url"
)

// NewLogServer returns a server that takes the files that a station uploads
// with HTTP POST or PUT (N01.FR.26). It asks for HTTP Basic authentication with
// user, and answers 401 to a station that sends another one (N01.FR.27 and
// N01.FR.28). It keeps no file.
func NewLogServer(user *url.Userinfo) http.Handler {
	want := user.String()

	return http.HandlerFunc(func(
		writer http.ResponseWriter, request *http.Request,
	) {
		name, password, _ := request.BasicAuth()
		got := url.UserPassword(name, password).String()

		if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != equal {
			writer.Header().Set("WWW-Authenticate", `Basic realm="logs"`)
			http.Error(writer, "wrong user", http.StatusUnauthorized)

			return
		}

		if request.Method != http.MethodPost &&
			request.Method != http.MethodPut {
			writer.Header().Set("Allow", "POST, PUT")
			http.Error(writer, "upload a file", http.StatusMethodNotAllowed)

			return
		}

		_, err := io.Copy(io.Discard,
			http.MaxBytesReader(writer, request.Body, maxRequestBytes))
		if err != nil {
			http.Error(writer, "read the file", http.StatusBadRequest)

			return
		}

		writer.WriteHeader(http.StatusCreated)
	})
}

// equal is what subtle.ConstantTimeCompare returns for equal texts.
const equal = 1

// LogValues returns the values of the log servers for the stories, by name: the
// locations with the user, for HTTP and for HTTPS.
func LogValues(user *url.Userinfo, httpHost, httpsHost string) map[string]any {
	location := func(scheme, host string) string {
		address := &url.URL{ //nolint:exhaustruct_v5 // the rest is empty
			Scheme: scheme, User: user, Host: host, Path: "/logs/",
		}

		return address.String()
	}

	return map[string]any{
		"http-log-location":  location("http", httpHost),
		"https-log-location": location("https", httpsHost),
	}
}
