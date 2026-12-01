"""Generate the JSON document embedded and served by the gateway."""
import json
from pathlib import Path

base = Path(__file__).resolve().parents[1]
station_ids = ["power", "signal", "router", "memory", "core"]

def obj(properties):
    return {"type": "object", "properties": properties, "required": list(properties)}

def ref(name):
    return {"$ref": "#/components/schemas/" + name}

def content(schema):
    return {"application/json": {"schema": schema}}

def response(schema, description):
    return {"description": description, "content": content(ref(schema))}

schemas = {
    "Credentials": obj({"username": {"type": "string", "pattern": "^[A-Za-z0-9_]{3,32}$"}, "password": {"type": "string", "format": "password", "description": "8–72 байта UTF-8"}}),
    "Session": obj({"accessToken": {"type":"string"}, "username": {"type":"string"}}),
    "Progress": obj({"completed": {"type":"array", "uniqueItems":True, "items":ref("Station")}}),
    "Station": {"type":"string", "enum":station_ids},
    "Error": obj({"error":{"type":"string"}}),
}
paths = {}
def add(path, method, title, status, schema, errors, security=None, login_body=False, station=False):
    result = {"summary": title, "tags": ["Прогресс" if path.startswith("/progress") else "Аккаунт"], "responses": {status: response(schema, title) if schema else {"description": title}}}
    if login_body:
        result["requestBody"] = {"required": True, "content": content(ref("Credentials"))}
    if security:
        result["security"] = [{security:[]}]
    if station:
        result["parameters"] = [{"in":"path","name":"id","required":True,"schema":ref("Station")}]
    for code, msg in errors.items():
        result["responses"][str(code)] = response("Error", msg)
    if path.startswith("/auth/") and schema == "Session":
        result["responses"][status]["headers"] = {"Set-Cookie":{"description":"Обновляет HttpOnly cookie refresh_token", "schema":{"type":"string"}}}
    result["responses"]["403"] = response("Error","Недопустимый Origin")
    result["responses"]["502"] = response("Error","Сервис недоступен")
    result["responses"]["500"] = response("Error","Внутренняя ошибка")
    paths.setdefault(path,{})[method]=result

add("/auth/register","post","Создать аккаунт","201","Session",{400:"Некорректные данные",409:"Имя занято",503:"Аккаунт создан, требуется повторный вход"},login_body=True)
add("/auth/login","post","Войти","200","Session",{400:"Некорректные данные",401:"Неверные учётные данные"},login_body=True)
add("/auth/refresh","post","Обновить сессию","200","Session",{401:"Cookie отсутствует, истекла или уже обновлена"},"refreshCookie")
add("/auth/logout","post","Завершить сессию","204",None,{},"refreshCookie")
add("/progress","get","Получить пройденные станции","200","Progress",{401:"Неверный или истёкший токен"},"bearer")
add("/progress","delete","Начать прохождение заново","200","Progress",{401:"Неверный или истёкший токен"},"bearer")
add("/progress/stations/{id}","put","Отметить станцию пройденной","200","Progress",{400:"Неизвестный идентификатор",401:"Неверный или истёкший токен"},"bearer",station=True)
doc = {"openapi":"3.0.3","info":{"title":"Взлом системы","version":"1.0.0","description":"API регистрации и сохранения прохождения WebAR-квеста. Для действий с cookie требуется заголовок Origin из списка ALLOWED_ORIGINS."},"servers":[{"url":"/api/v1"}],"paths":paths,"components":{"schemas":schemas,"securitySchemes":{"bearer":{"type":"http","scheme":"bearer","bearerFormat":"JWT"},"refreshCookie":{"type":"apiKey","in":"cookie","name":"refresh_token"}}}}
(base/"backend/gateway/spec/openapi.json").write_text(json.dumps(doc, ensure_ascii=False, indent=2)+"\n",encoding="utf-8")
