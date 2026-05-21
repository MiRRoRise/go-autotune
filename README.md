Встраиваемый фреймворк на Go для автоматической адаптации пула воркеров микросервиса под нагрузку с системой мониторинга.

Быстрый старт

```bash
docker compose up -d
```

Открыть в браузере:

http://localhost:8080 — дашборд

http://localhost:3000 — Grafana (admin / admin)

http://localhost:9090 — Prometheus


Подать нагрузку:

```bash
wrk -t4 -c50 -d30s http://localhost:8080/work
```

В config.yaml можно изменять параметры регуляторов