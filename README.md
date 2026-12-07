# Laravel Go todo app

## xCloud deploy test

This Git deployment fixture uses Laravel Go, MySQL and the starter’s Inertia React frontend. Build from the repository root with Go 1.27+ and Node.js 24.11+ from the 24.x series.

```sh
npm ci && npm run build && CGO_ENABLED=0 go build -o app .
```

Use the same runtime environment for migrations, the web server, the queue worker and the scheduler. Start with `.env.example`, set `DATABASE_URL` to the MySQL connection URL, set a persistent `APP_KEY` (generate one with `./app key:generate` in a writable .env), and set `APP_URL` to the public site URL. Set `APP_ENV=production` and `APP_DEBUG=false`. Keep `QUEUE_CONNECTION=database`. Deploy the binary alongside `public/build` and run commands from the release directory.

| Process | Command |
| --- | --- |
| Migrate on deploy | `./app migrate --force` |
| Start behind the xCloud proxy | `SERVER_HOST=127.0.0.1 SERVER_PORT="$PORT" ./app` |
| Run a supervised queue worker | `./app queue:work` |
| Run from cron every minute | `./app schedule:run` |

Set `PORT` to the port assigned by the host. Check `/up` for server health. At `/`, create a todo, refresh its status after the worker runs, then toggle and delete it. The worker marks the todo **Processed** independently of its completion checkbox. Each scheduler run writes **xCloud scheduler heartbeat** to stderr when the task is due.
