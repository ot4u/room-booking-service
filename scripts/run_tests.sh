#!/bin/bash

set -e

echo "Запуск всех тестов Room Booking Service"
echo "======================================="

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

TOTAL_TESTS=0
FAILED_TESTS=0
TEST_ENV_STARTED=false

cleanup() {
    if [ "$TEST_ENV_STARTED" = true ]; then
        echo -e "\n${YELLOW}Остановка тестового окружения...${NC}"
        docker compose -f tests/docker-compose.e2e.yaml down -v >/dev/null 2>&1 || true
    fi
}

trap cleanup EXIT

run_test() {
    local test_name=$1
    local test_command=$2

    TOTAL_TESTS=$((TOTAL_TESTS + 1))
    echo -e "\n${BLUE}Запуск: $test_name${NC}"

    if eval "$test_command"; then
        echo -e "${GREEN}УСПЕХ: $test_name${NC}"
    else
        echo -e "${RED}ОШИБКА: $test_name${NC}"
        FAILED_TESTS=$((FAILED_TESTS + 1))
    fi
}

wait_for_service() {
    local url=$1
    local timeout=$2
    local elapsed=0

    echo -n "Ожидание доступности $url"

    while [ $elapsed -lt $timeout ]; do
        if curl -fsS "$url" >/dev/null 2>&1; then
            echo -e " ${GREEN}✓${NC}"
            return 0
        fi

        echo -n "."
        sleep 2
        elapsed=$((elapsed + 2))
    done

    echo -e " ${RED}✗${NC}"
    return 1
}

if [ ! -f "go.mod" ]; then
    echo -e "${RED}Ошибка: запускайте скрипт из корня проекта${NC}"
    exit 1
fi

echo -e "\n${YELLOW}1. Unit тесты${NC}"
run_test "unit" "go test -v ./tests/unit/service/..."

echo -e "\n${YELLOW}2. Integration тесты${NC}"
run_test "integration" "go test -v ./tests/integration/..."

echo -e "\n${YELLOW}3. Подготовка окружения для e2e и load${NC}"
if docker compose -f tests/docker-compose.e2e.yaml up -d --build; then
    TEST_ENV_STARTED=true
else
    echo -e "${RED}Не удалось поднять тестовое окружение${NC}"
    exit 1
fi

if ! wait_for_service "http://localhost:8081/_info" 60; then
    echo -e "${RED}Сервис не поднялся вовремя${NC}"
    docker compose -f tests/docker-compose.e2e.yaml logs
    exit 1
fi

echo -e "\n${YELLOW}4. E2E тесты${NC}"
run_test "e2e" "go test -v ./tests/e2e/..."

echo -e "\n${YELLOW}5. Seed тестовых данных${NC}"
if docker compose -f tests/docker-compose.e2e.yaml exec -T room-booking-service go run cmd/seed/main.go; then
    echo -e "${GREEN}Seed выполнен${NC}"
else
    echo -e "${RED}Ошибка при seed${NC}"
    exit 1
fi

echo -e "\n${YELLOW}6. Load тесты${NC}"
run_test "load" "go run ./tests/loadtest -base-url http://localhost:8081"

echo -e "\n${YELLOW}=======================================${NC}"
echo -e "${YELLOW}ИТОГИ:${NC}"

SUCCESS_TESTS=$((TOTAL_TESTS - FAILED_TESTS))

if [ $FAILED_TESTS -eq 0 ]; then
    echo -e "${GREEN}ВСЕ ТЕСТЫ ПРОЙДЕНЫ${NC}"
    echo -e "${GREEN}Успешно: $SUCCESS_TESTS/$TOTAL_TESTS${NC}"
    exit 0
fi

echo -e "${RED}ЕСТЬ УПАВШИЕ ТЕСТЫ${NC}"
echo -e "${GREEN}Успешно: $SUCCESS_TESTS/$TOTAL_TESTS${NC}"
echo -e "${RED}Упало: $FAILED_TESTS${NC}"
exit 1
