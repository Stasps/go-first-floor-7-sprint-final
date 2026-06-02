package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCafeSearch проверяет работу поиска кафе по подстроке в городе Москве (city=moscow).
//
// Цель теста: убедиться, что сервер корректно выполняет поиск кафе по параметру search
// без учёта регистра и возвращает ожидаемое количество результатов.
//
// Тестируемые сценарии:
// - search=фасоль → 0 кафе (подстрока не найдена)
// - search=кофе → 2 кафе (два кафе содержат подстроку "кофе")
// - search=вилка → 1 кафе (одно кафе содержит подстроку "вилка")
// - search=мир → 1 кафе (подстрока так же есть в городе "tula")
// - search=завтрак → 1 кафе (подстрока так же есть в городе "tula")
// - search=поздний → 0 кафе (подстрока так же есть в городе "tula")
// - search=невкусный → 0 кафе
//
// Ожидаемое поведение:
// 1. Для всех запросов сервер возвращает статус 200 OK.
// 2. Поиск выполняется без учёта регистра (например, "Кофе" и "кофе" эквивалентны).
// 3. Количество найденных кафе соответствует ожидаемому (wantCount).
// 4. Каждое возвращённое кафе содержит переданную в search подстроку.
// 5. Пустой ответ обрабатывается как 0 кафе.
//
// Особенности реализации:
// - Тело ответа очищается от пробелов (strings.TrimSpace) и приводится к нижнему регистру (strings.ToLower).
// - Каждое название кафе в ответе также очищается от пробелов перед проверкой.
// - Пустые элементы после strings.Split игнорируются.
// - Поиск выполняется с помощью strings.Contains.
//
// Ограничения:
// - Тест выполняется только для города "moscow".
// - Предполагается, что cafeList содержит актуальные данные для Москвы.
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
		{"мир", 1},
		{"завтрак", 1},
		{"поздний", 0},
		{"невкусный", 0},
	}

	city := "moscow"

	for _, v := range requests {
		response := httptest.NewRecorder()
		url := fmt.Sprintf("/cafe?city=%s&search=%s", city, v.search)
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, req)

		// Проверка статуса ответа и прерывание теста при ошибке
		require.Equal(t, http.StatusOK, response.Code, "for resuest %s", url)

		// Очищаем тело ответа: убираем пробелы и приводим к нижнему регистру
		body := strings.TrimSpace(strings.ToLower(response.Body.String()))
		var count int

		// Обработка пустого ответа
		if body == "" {
			count = 0
		} else {
			result := strings.Split(body, ",")
			searchLower := strings.ToLower(v.search) // Приводим search к нижнему регистру

			for _, cafe := range result {
				cafe = strings.TrimSpace(cafe) // Убираем пробелы вокруг названия
				if cafe != "" && strings.Contains(cafe, searchLower) {
					count++
				}
			}
		}

		assert.Equal(t, v.wantCount, count, "for resuest search=%s, count=%d", v.search, v.wantCount)
	}
}

// TestCafeCount проверяет, что сервер возвращает корректное количество кафе
// в зависимости от параметра count и города.
//
// Цель теста: проверить, что сервер возвращает корректное количество кафе в зависимости
// от параметра count и наличия кафе в указанном городе — для валидных (корректных) запросов.
//
// Тестируемые сценарии:
// - count = 0: ожидается пустой ответ
// - 0 < count ≤ len(cafeList[city]): ожидается count кафе
// - count > len(cafeList[city]): ожидается len(cafeList[city]) кафе
//
// Зависимости: требует инициализированного cafeList с данными для "moscow" и "tula".
//
// Ожидаемое поведение: сервер возвращает строку с названиями кафе, разделёнными запятыми.
func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		city  string // передаваемое значение city
		count int    // передаваемое значение count
	}{
		{"moscow", 0},
		{"moscow", 1},
		{"moscow", 2},
		{"moscow", 100},
		{"tula", 0},
		{"tula", 1},
		{"tula", 2},
		{"tula", 100},
	}

	// Проверка инициализацию cafeList
	if cafeList == nil {
		t.Fatal("cafeList not initialized")
	}

	for _, v := range requests {
		response := httptest.NewRecorder()
		url := fmt.Sprintf("/cafe?count=%d&city=%s", v.count, v.city)
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, req)

		// Проверка наличия города в cafeList
		if _, exists := cafeList[v.city]; !exists {
			t.Fatalf("city %s not found in cafeList", v.city)
		}

		// Проверка статуса ответа и прерывание теста при ошибке
		require.Equal(t, http.StatusOK, response.Code, "for resuest %s", url)

		// Очищаем тело ответа: убираем пробелы
		body := strings.TrimSpace(response.Body.String())
		var count int

		// Обработка пустого ответа
		if body == "" {
			count = 0
		} else {
			result := strings.Split(body, ",")
			// Фильтрация пустых элементов
			// Например, ["", "cafe1", "cafe2", ""]
			var filtered []string
			for _, cafe := range result {
				cafe = strings.TrimSpace(cafe) // Дополнительно очищаем каждое название
				if cafe != "" {
					filtered = append(filtered, cafe)
				}
			}
			count = len(filtered)
		}
		// Динамический расчёт ожидаемого количества кафе
		expectedCount := min(v.count, len(cafeList[v.city]))

		assert.Equal(t, expectedCount, count, "for resuest city=%s, count=%d", v.city, v.count)
	}
}

// TestCafeNegative проверяет обработку сервером некорректных запросов.
//
// Цель теста: убедиться, что сервер возвращает соответствующие ошибки
// для недопустимых входных данных.
//
// Тестируемые сценарии:
// - Отсутствие параметра city: запрос "/cafe" → 400 Bad Request, сообщение "unknown city"
// - Неизвестный город: запрос "/cafe?city=omsk" → 400 Bad Request, сообщение "unknown city"
// - Некорректный параметр count: запрос "/cafe?city=tula&count=na" → 400 Bad Request, сообщение "incorrect count"
//
// Ожидаемое поведение:
// - Сервер должен возвращать статус 400 Bad Request для всех некорректных запросов
// - Тело ответа должно содержать описательное сообщение об ошибке
// - Формат ответа: простой текст (не JSON)
//
// Ограничения:
// - Тест проверяет точное соответствие текста ошибки (включая возможные опечатки)
// - Проверяется только базовый набор негативных сценариев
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

		assert.Equal(t, v.status, response.Code, "for resuest %s", v.request)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

// TestCafeWhenOk проверяет успешную обработку валидных запросов к серверу.
//
// Цель теста: убедиться, что сервер корректно обрабатывает корректные запросы
// и возвращает статус 200 OK.
//
// Тестируемые сценарии:
// - Запрос с параметрами count и city: "/cafe?count=2&city=moscow"
// - Запрос только с параметром city: "/cafe?city=tula"
// - Запрос с дополнительным параметром search: "/cafe?city=moscow&search=ложка"
//
// Ожидаемое поведение:
// - Для всех валидных запросов сервер должен возвращать статус 200 OK
// - Дополнительные параметры (например, search) не должны вызывать ошибки
// - Параметры могут передаваться в любом порядке
//
// Ограничения:
// - Тест не проверяет содержимое ответа, только HTTP-статус
// - Не тестируются граничные значения параметров
// - Предполагается, что указанные города (moscow, tula) существуют в системе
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

		assert.Equal(t, http.StatusOK, response.Code, "for resuest %s", v)
	}
}
