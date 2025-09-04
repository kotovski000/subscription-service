package docs

import (
	"github.com/gofiber/fiber/v2"
)

// @title Subscription Service API
// @version 1.0
// @description REST сервис для агрегации данных об онлайн-подписках пользователей
// @termsOfService http://swagger.io/terms/
// @contact.name API Support
// @contact.email support@subscription-service.com
// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html
// @host localhost:8080
// @BasePath /

func SetupSwagger(app *fiber.App) {
	app.Get("/swagger/doc.json", func(c *fiber.Ctx) error {
		return c.JSON(swaggerInfo)
	})
}

var swaggerInfo = map[string]interface{}{
	"swagger": "2.0",
	"info": map[string]interface{}{
		"description": "REST сервис для агрегации данных об онлайн-подписках пользователей",
		"title":       "Subscription Service API",
		"version":     "1.0",
	},
	"host":     "localhost:8080",
	"basePath": "/",
	"paths": map[string]interface{}{
		"/api/v1/subscriptions": map[string]interface{}{
			"post": map[string]interface{}{
				"summary":     "Создать подписку",
				"description": "Создает новую запись о подписке пользователя",
				"consumes":    []string{"application/json"},
				"produces":    []string{"application/json"},
				"parameters": []map[string]interface{}{
					{
						"in":          "body",
						"name":        "body",
						"description": "Данные для создания подписки",
						"required":    true,
						"schema": map[string]interface{}{
							"$ref": "#/definitions/CreateSubscriptionRequest",
						},
					},
				},
				"responses": map[string]interface{}{
					"201": map[string]interface{}{
						"description": "Подписка создана",
						"schema": map[string]interface{}{
							"$ref": "#/definitions/SubscriptionResponse",
						},
					},
					"400": map[string]interface{}{
						"description": "Неверный запрос",
					},
					"500": map[string]interface{}{
						"description": "Внутренняя ошибка сервера",
					},
				},
			},
			"get": map[string]interface{}{
				"summary":     "Список подписок",
				"description": "Возвращает список всех подписок с пагинацией",
				"produces":    []string{"application/json"},
				"parameters": []map[string]interface{}{
					{
						"in":          "query",
						"name":        "limit",
						"description": "Лимит (по умолчанию 10)",
						"required":    false,
						"type":        "integer",
					},
					{
						"in":          "query",
						"name":        "offset",
						"description": "Смещение (по умолчанию 0)",
						"required":    false,
						"type":        "integer",
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Успешный ответ",
						"schema": map[string]interface{}{
							"type": "array",
							"items": map[string]interface{}{
								"$ref": "#/definitions/SubscriptionResponse",
							},
						},
					},
					"500": map[string]interface{}{
						"description": "Внутренняя ошибка сервера",
					},
				},
			},
		},
		"/api/v1/subscriptions/{id}": map[string]interface{}{
			"get": map[string]interface{}{
				"summary":     "Получить подписку",
				"description": "Возвращает подписку по указанному ID",
				"produces":    []string{"application/json"},
				"parameters": []map[string]interface{}{
					{
						"in":          "path",
						"name":        "id",
						"description": "ID подписки",
						"required":    true,
						"type":        "integer",
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Успешный ответ",
						"schema": map[string]interface{}{
							"$ref": "#/definitions/SubscriptionResponse",
						},
					},
					"404": map[string]interface{}{
						"description": "Подписка не найдена",
					},
					"500": map[string]interface{}{
						"description": "Внутренняя ошибка сервера",
					},
				},
			},
			"put": map[string]interface{}{
				"summary":     "Обновить подписку",
				"description": "Обновляет данные подписки по указанному ID",
				"consumes":    []string{"application/json"},
				"produces":    []string{"application/json"},
				"parameters": []map[string]interface{}{
					{
						"in":          "path",
						"name":        "id",
						"description": "ID подписки",
						"required":    true,
						"type":        "integer",
					},
					{
						"in":          "body",
						"name":        "body",
						"description": "Данные для обновления",
						"required":    true,
						"schema": map[string]interface{}{
							"$ref": "#/definitions/UpdateSubscriptionRequest",
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Подписка обновлена",
						"schema": map[string]interface{}{
							"$ref": "#/definitions/SubscriptionResponse",
						},
					},
					"400": map[string]interface{}{
						"description": "Неверный запрос",
					},
					"404": map[string]interface{}{
						"description": "Подписка не найдена",
					},
					"500": map[string]interface{}{
						"description": "Внутренняя ошибка сервера",
					},
				},
			},
			"delete": map[string]interface{}{
				"summary":     "Удалить подписку",
				"description": "Удаляет подписку по указанному ID",
				"produces":    []string{"application/json"},
				"parameters": []map[string]interface{}{
					{
						"in":          "path",
						"name":        "id",
						"description": "ID подписки",
						"required":    true,
						"type":        "integer",
					},
				},
				"responses": map[string]interface{}{
					"204": map[string]interface{}{
						"description": "Подписка удалена",
					},
					"404": map[string]interface{}{
						"description": "Подписка не найдена",
					},
					"500": map[string]interface{}{
						"description": "Внутренняя ошибка сервера",
					},
				},
			},
		},
		"/api/v1/subscriptions/user/{user_id}": map[string]interface{}{
			"get": map[string]interface{}{
				"summary":     "Получить подписки пользователя",
				"description": "Возвращает все подписки указанного пользователя",
				"produces":    []string{"application/json"},
				"parameters": []map[string]interface{}{
					{
						"in":          "path",
						"name":        "user_id",
						"description": "UUID пользователя",
						"required":    true,
						"type":        "string",
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Успешный ответ",
						"schema": map[string]interface{}{
							"type": "array",
							"items": map[string]interface{}{
								"$ref": "#/definitions/SubscriptionResponse",
							},
						},
					},
					"400": map[string]interface{}{
						"description": "Неверный user ID",
					},
					"500": map[string]interface{}{
						"description": "Внутренняя ошибка сервера",
					},
				},
			},
		},
		"/api/v1/subscriptions/total-cost": map[string]interface{}{
			"post": map[string]interface{}{
				"summary":     "Подсчитать стоимость",
				"description": "Подсчитывает суммарную стоимость подписок за период с фильтрацией",
				"consumes":    []string{"application/json"},
				"produces":    []string{"application/json"},
				"parameters": []map[string]interface{}{
					{
						"in":          "body",
						"name":        "body",
						"description": "Параметры расчета",
						"required":    true,
						"schema": map[string]interface{}{
							"$ref": "#/definitions/TotalCostRequest",
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Успешный расчет",
						"schema": map[string]interface{}{
							"$ref": "#/definitions/TotalCostResponse",
						},
					},
					"400": map[string]interface{}{
						"description": "Неверный запрос",
					},
					"500": map[string]interface{}{
						"description": "Внутренняя ошибка сервера",
					},
				},
			},
		},
	},
	"definitions": map[string]interface{}{
		"CreateSubscriptionRequest": map[string]interface{}{
			"type":     "object",
			"required": []string{"service_name", "price", "user_id", "start_date"},
			"properties": map[string]interface{}{
				"service_name": map[string]interface{}{
					"type":        "string",
					"example":     "Yandex Plus",
					"description": "Название сервиса",
				},
				"price": map[string]interface{}{
					"type":        "integer",
					"example":     400,
					"description": "Стоимость месячной подписки",
				},
				"user_id": map[string]interface{}{
					"type":        "string",
					"format":      "uuid",
					"example":     "60601fee-2bf1-4721-ae6f-7636e79a0cba",
					"description": "ID пользователя",
				},
				"start_date": map[string]interface{}{
					"type":        "string",
					"example":     "07-2025",
					"description": "Дата начала подписки (MM-YYYY)",
				},
				"end_date": map[string]interface{}{
					"type":        "string",
					"example":     "12-2025",
					"description": "Дата окончания подписки (MM-YYYY)",
				},
			},
		},
		"UpdateSubscriptionRequest": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"service_name": map[string]interface{}{
					"type":        "string",
					"example":     "Yandex Plus Premium",
					"description": "Название сервиса",
				},
				"price": map[string]interface{}{
					"type":        "integer",
					"example":     500,
					"description": "Стоимость месячной подписки",
				},
				"end_date": map[string]interface{}{
					"type":        "string",
					"example":     "12-2026",
					"description": "Дата окончания подписки (MM-YYYY)",
				},
			},
		},
		"SubscriptionResponse": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type":        "integer",
					"description": "ID подписки",
				},
				"service_name": map[string]interface{}{
					"type":        "string",
					"description": "Название сервиса",
				},
				"price": map[string]interface{}{
					"type":        "integer",
					"description": "Стоимость месячной подписки",
				},
				"user_id": map[string]interface{}{
					"type":        "string",
					"format":      "uuid",
					"description": "ID пользователя",
				},
				"start_date": map[string]interface{}{
					"type":        "string",
					"format":      "date-time",
					"description": "Дата начала подписки",
				},
				"end_date": map[string]interface{}{
					"type":        "string",
					"format":      "date-time",
					"description": "Дата окончания подписки",
				},
				"created_at": map[string]interface{}{
					"type":        "string",
					"format":      "date-time",
					"description": "Дата создания",
				},
				"updated_at": map[string]interface{}{
					"type":        "string",
					"format":      "date-time",
					"description": "Дата обновления",
				},
			},
		},
		"TotalCostRequest": map[string]interface{}{
			"type":     "object",
			"required": []string{"start_period", "end_period"},
			"properties": map[string]interface{}{
				"start_period": map[string]interface{}{
					"type":        "string",
					"example":     "01-2024",
					"description": "Начало периода (MM-YYYY)",
				},
				"end_period": map[string]interface{}{
					"type":        "string",
					"example":     "12-2024",
					"description": "Конец периода (MM-YYYY)",
				},
				"user_id": map[string]interface{}{
					"type":        "string",
					"format":      "uuid",
					"example":     "60601fee-2bf1-4721-ae6f-7636e79a0cba",
					"description": "ID пользователя для фильтрации",
				},
				"service_name": map[string]interface{}{
					"type":        "string",
					"example":     "Yandex Plus",
					"description": "Название сервиса для фильтрации",
				},
			},
		},
		"TotalCostResponse": map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"total_cost": map[string]interface{}{
					"type":        "integer",
					"description": "Суммарная стоимость",
				},
				"count": map[string]interface{}{
					"type":        "integer",
					"description": "Количество подписок",
				},
			},
		},
	},
}
