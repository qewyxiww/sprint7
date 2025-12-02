package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}
func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	tests := []struct {
		name string
		url  string
		want int
	}{
		{
			name: "count=0",
			url:  "/cafe?city=moscow&count=0",
			want: 0,
		},
		{
			name: "count=1",
			url:  "/cafe?city=moscow&count=1",
			want: 1,
		},
		{
			name: "count=2",
			url:  "/cafe?city=moscow&count=2",
			want: 2,
		},
		{
			name: "count больше чем доступно",
			url:  "/cafe?city=moscow&count=100",
			want: len(cafeList["moscow"]),
		},
		{
			name: "count не указан (по умолчанию 25, но кафе меньше)",
			url:  "/cafe?city=moscow",
			want: len(cafeList["moscow"]),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", tt.url, nil)

			handler.ServeHTTP(response, req)

			require.Equal(t, http.StatusOK, response.Code, "Запрос должен быть успешным")

			body := strings.TrimSpace(response.Body.String())

			if tt.want == 0 {
				assert.Empty(t, body, "Тело ответа должно быть пустым при count=0")
			} else {
				cafes := strings.Split(body, ",")
				assert.Equal(t, tt.want, len(cafes), "Количество возвращенных кафе не совпадает")
			}
		})
	}
}
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	tests := []struct {
		name      string
		url       string
		wantCount int
		searchStr string
	}{
		{
			name:      "search=фасоль (ничего не найдено)",
			url:       "/cafe?city=moscow&search=фасоль",
			wantCount: 0,
			searchStr: "фасоль",
		},
		{
			name:      "search=кофе (2 результата)",
			url:       "/cafe?city=moscow&search=кофе",
			wantCount: 2,
			searchStr: "кофе",
		},
		{
			name:      "search=вилка (1 результат)",
			url:       "/cafe?city=moscow&search=вилка",
			wantCount: 1,
			searchStr: "вилка",
		},
		{
			name:      "search=Завтраки (регистр не важен)",
			url:       "/cafe?city=moscow&search=Завтраки",
			wantCount: 1,
			searchStr: "Завтраки",
		},
		{
			name:      "search=СТУДЕНТ (регистр не важен)",
			url:       "/cafe?city=moscow&search=СТУДЕНТ",
			wantCount: 1,
			searchStr: "СТУДЕНТ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			req := httptest.NewRequest("GET", tt.url, nil)

			handler.ServeHTTP(response, req)

			require.Equal(t, http.StatusOK, response.Code, "Запрос должен быть успешным")

			body := strings.TrimSpace(response.Body.String())

			if tt.wantCount == 0 {
				assert.Empty(t, body, "Тело ответа должно быть пустым при отсутствии результатов")
			} else {
				cafes := strings.Split(body, ",")
				assert.Equal(t, tt.wantCount, len(cafes), "Количество найденных кафе не совпадает")

				// Проверяем, что каждое кафе содержит искомую строку (без учета регистра)
				searchLower := strings.ToLower(tt.searchStr)
				for _, cafe := range cafes {
					cafeLower := strings.ToLower(cafe)
					assert.True(t, strings.Contains(cafeLower, searchLower),
						"Кафе '%s' не содержит строку '%s'", cafe, tt.searchStr)
				}
			}
		})
	}
}
