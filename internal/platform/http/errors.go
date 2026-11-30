package http

import (
	"errors"
	"fmt"
	"html"
	"log/slog"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
)

const ContentTypeProblemJSON = "application/problem+json"

type ProblemType string

// エラー URI 定義一覧
const ProblemBaseURI = "/"
const (
	// TypeAboutBlank はエラータイプが HTTP ステータスコード以上の意味を持たない場合のデフォルトフォールバック
	// reference: https://www.rfc-editor.org/rfc/rfc9457.html#section-4.2-1
	TypeAboutBlank ProblemType = "about:blank"

	// TypeUndefined はエラータイプが未定義の場合に利用される定義
	TypeUndefined ProblemType = ProblemBaseURI + "undefined"

	// TypeNotImplemented は未実装のエラータイプを示す定義（なるべく早く実装する必要がある）
	TypeNotImplemented ProblemType = ProblemBaseURI + "not-implemented"
)

type ProblemDetails struct {
	Type     ProblemType `json:"type"`               // エラー種別を示すURI（デフォルト: "about:blank"）
	Title    string      `json:"title"`              // 人間が読める短い要約（typeごとに固定）
	Status   int         `json:"status"`             // HTTPステータスコード
	Detail   string      `json:"detail,omitempty"`   // この発生インスタンス固有の詳細説明
	Instance string      `json:"instance,omitempty"` // 発生したリクエストのパス（例: "/api/users/123"）

	// RFC 9457 の拡張メンバー（Extension Members）:バリデーションエラー詳細など
	Errors map[string]string `json:"errors,omitempty"`

	// 内部ログ出力用の元エラー（JSONには出力しない）
	Cause error `json:"-"`
}

func (p *ProblemDetails) Error() string {
	if p.Cause != nil {
		return fmt.Sprintf("%s: %s (cause: %v)", p.Title, p.Detail, p.Cause)
	}
	return fmt.Sprintf("%s: %s", p.Title, p.Detail)
}

func (p *ProblemDetails) StatusCode() int {
	return p.Status
}

// NewDefaultError は、HTTPステータスコードと詳細メッセージを指定して、デフォルトのProblemDetailsを生成する
func NewDefaultError(status int, detail string) *ProblemDetails {
	return &ProblemDetails{
		Type:   TypeAboutBlank,
		Title:  http.StatusText(status),
		Status: status,
		Detail: detail,
	}
}

// NewUndefinedError はエラータイプが未定義の異常なエラーが発生した場合に返却する
func NewUndefinedError(detail string, fieldErrors map[string]string) *ProblemDetails {
	return &ProblemDetails{
		Type:   TypeUndefined,
		Title:  http.StatusText(http.StatusBadRequest),
		Status: http.StatusBadRequest,
		Detail: detail,
		Errors: fieldErrors,
	}
}

// NewNotImplementedError は考慮済みであるが未実装のエラーが発生した場合に返却する
func NewNotImplementedError(status int, detail string, fieldErrors map[string]string) *ProblemDetails {
	return &ProblemDetails{
		Type:   TypeNotImplemented,
		Title:  http.StatusText(http.StatusNotImplemented),
		Status: status,
		Detail: detail,
		Errors: fieldErrors,
	}
}

// toProblemDetails は任意のエラーを *ProblemDetails に変換する
func toProblemDetails(err error, instancePath string) *ProblemDetails {
	var pb *ProblemDetails
	// ProblemDetails 型のエラーであればそのまま返却する
	if errors.As(err, &pb) {
		if pb.Status == 0 {
			pb.Status = http.StatusInternalServerError
		}
		if pb.Type == "" {
			pb.Type = TypeAboutBlank
		}
		if pb.Title == "" {
			pb.Title = http.StatusText(pb.Status)
		}
		if pb.Instance == "" {
			pb.Instance = instancePath
		}
		return pb
	}

	// echo.HTTPError 形式のエラーであれば、ProblemDetails に変換する
	var he *echo.HTTPError
	if errors.As(err, &he) {
		status := he.Code
		if status == 0 {
			status = http.StatusInternalServerError
		}
		detail := he.Message
		if detail == "" {
			detail = http.StatusText(status)
		}
		return &ProblemDetails{
			Type:     TypeAboutBlank,
			Title:    http.StatusText(status),
			Status:   status,
			Detail:   detail,
			Instance: instancePath,
			Cause:    errors.Unwrap(he),
		}
	}

	// echo.ErrNotFound などの echo.HTTPStatusCoder 実装エラーを ProblemDetails に変換する
	var sc echo.HTTPStatusCoder
	if errors.As(err, &sc) {
		if status := sc.StatusCode(); status != 0 {
			detail := http.StatusText(status)
			if status >= http.StatusInternalServerError {
				detail = "An unexpected error occurred."
			}
			return &ProblemDetails{
				Type:     TypeAboutBlank,
				Title:    http.StatusText(status),
				Status:   status,
				Detail:   detail,
				Instance: instancePath,
				Cause:    err,
			}
		}
	}

	// Unexpected なエラーは、内部情報を隠して 500 Internal Server Error として返却する
	// Cause に元のエラーを保持し、ログに詳細情報を出力する
	return &ProblemDetails{
		Type:     TypeAboutBlank,
		Title:    http.StatusText(http.StatusInternalServerError),
		Status:   http.StatusInternalServerError,
		Detail:   "An unexpected error occurred.",
		Instance: instancePath,
		Cause:    err,
	}
}

// NewEchoErrorHandler は、Echo フレーム向けのカスタムエラーハンドラを定義する
func NewEchoErrorHandler(logger *slog.Logger) echo.HTTPErrorHandler {
	return func(c *echo.Context, err error) {
		// レスポンスが返却されていた場合は何もしない
		if resp, unwrapErr := echo.UnwrapResponse(c.Response()); unwrapErr == nil && resp.Committed {
			return
		}

		req := c.Request()
		path := req.URL.Path
		prob := toProblemDetails(err, path)

		// HTTP Status Code における Server Error 系 (5xx) エラーの場合は、サーバーログに詳細を記録する
		if prob.Status >= http.StatusInternalServerError {
			logger.ErrorContext(req.Context(), "Internal Server Error",
				slog.Int("status", prob.Status),
				slog.String("path", path),
				slog.String("method", req.Method),
				slog.Any("error", err),
			)
		}

		if req.Method == http.MethodHead {
			// HEAD リクエストの場合は、レスポンスボディを返却せずにステータスコードのみ返却する
			c.NoContent(prob.Status)
			return
		}

		// JSON レスポンスが要求されていることが明らかな場合は、Problem+JSON 形式で返却する
		accept := req.Header.Get(echo.HeaderAccept)
		if strings.HasPrefix(path, "/api/") ||
			strings.Contains(accept, echo.MIMEApplicationJSON) ||
			strings.Contains(accept, ContentTypeProblemJSON) {
			c.Response().Header().Set(echo.HeaderContentType, ContentTypeProblemJSON)
			_ = c.JSON(prob.Status, prob)
			return
		}

		// 上記以外の場合は、HTML レスポンスを返却する
		c.Response().Header().Set(echo.HeaderContentType, echo.MIMETextHTMLCharsetUTF8)
		body := fmt.Sprintf(
			"<h1>%d %s</h1><p>%s</p>",
			prob.Status,
			html.EscapeString(prob.Title),
			html.EscapeString(prob.Detail),
		)
		_ = c.HTML(prob.Status, body)
	}
}
