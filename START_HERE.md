# Публикация Cobalt Coil для ifilippenkov

Исходники и конфигурации готовы. Профиль игрока предоставлен:
<https://arena.battlesnake.com/users/ifilippenkov>.
Сервер опубликован: <https://cobalt-coil-ifilippenkov.onrender.com>.
Змейка зарегистрирована: <https://arena.battlesnake.com/battlesnakes/b8e9c8ed-4316-4fcb-9442-1d459e5f31ac/profile>.
Все четыре лидерборда подключены. Инструкции ниже нужны для повторного развёртывания.

## Самый короткий путь

1. **GitHub:** создать открытый репозиторий `battlesnake-hillclimb` у `ifilippenkov`.
   Загрузить содержимое этой папки, включая `.github/`. В корне должны быть `go.mod`
   и `render.yaml`; папку `bin/` загружать не нужно.
2. **Render:** войти через GitHub → New → Blueprint → выбрать репозиторий.
   Проверить, что указан **Free**, и запустить. Если Blueprint просит оплату,
   создать обычный **Web Service → Free** по параметрам из [DEPLOY.md](DEPLOY.md).
3. **Проверка:** открыть выданный Render HTTPS-адрес и `/health`.
   Затем выполнить `scripts/check_endpoint.py` против публичного адреса.
4. **UptimeRobot:** бесплатный HTTP(S)-монитор на `/health` каждые 5 минут.
5. **Battlesnake:** в своём кабинете создать змейку **Cobalt Coil**.
   Server URL — фактический адрес Render **без `/move`**.
   Остальные поля готовы в [registration.json](registration.json).
6. **Игры:** пробная дуэль, затем подключить Duels, Standard, Royale и Constrictor.
   Проверить Active и рост числа матчей.

Один сервер обслуживает все четыре режима. Собственный платный домен не нужен:
используется поддомен `onrender.com` с HTTPS.

Подробные инструкции и ограничения: [DEPLOY.md](DEPLOY.md).
Запуск локально и hill climbing: [README.md](README.md).
Данные для сдачи: [SUBMISSION.md](SUBMISSION.md).

GitHub, Render и Battlesnake требуют входа владельца аккаунта. Ни пароль, ни
секретные токены в этот репозиторий не добавлять.
