go-mobile-api
=============

Go backend for our mobile clients (2019). Replaces
the PHP sync API. Endpoints:

    POST /api/v1/devices      register a device
    GET  /api/v1/sync?since=  pull changes
    POST /api/v1/push-tokens  store FCM token
Run
---

    go run main.go   # :8080
Layout
------
    main.go          entry, graceful shutdown
    routes/          handlers
    store/           SQLite (2019: sqlite before postgres)
