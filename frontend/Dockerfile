# The Odyssey web app as a static site behind nginx. Build it from this folder, with the address of
# the API the browser calls: docker build --build-arg VITE_API_URL=https://api.example.com -t odyssey-frontend .
FROM oven/bun:1 AS build
WORKDIR /app

# The dependency files come first, so the install is cached until they change.
COPY package.json bun.lock bunfig.toml ./
RUN bun install --frozen-lockfile

COPY . .

# The API address is baked into the build, so a build without it would make an app that cannot start.
ARG VITE_API_URL
RUN test -n "$VITE_API_URL" || { echo "Set the VITE_API_URL build argument to the address of the API." >&2; exit 1; }
RUN bun run build

FROM nginxinc/nginx-unprivileged:stable-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/build /usr/share/nginx/html
USER nginx
EXPOSE 8080
HEALTHCHECK CMD wget -qO /dev/null http://127.0.0.1:8080/ || exit 1
