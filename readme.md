# URL Shortener (Go)

A minimal Go-based URL shortener that loads routes from a simple `routes.txt` file and redirects short paths (like `/x`) to full URLs (like `https://www.google.com`).

---

## How It Works

The application reads your `routes.txt` file on startup:

Example file:
```
g -> https://www.google.com
yt -> https://youtube.com
```

Each line defines a mapping in the form `<short> -> <long-url>`. Visiting `http://localhost:8080/yt` redirects you to the defined target URL.

---

##  Deployment with Docker Compose

First, you have to build the image locally
```
$ docker build -t urlshortener:local .
```

Then, you have to create a routes.txt in the folder where your docker compose file is located
```
$ echo "yt -> https://youtube.com" > routes.txt
```

Lastly, add this to your docker compose file
```yaml
version: "3.9"

services:
  urlshortener:
    image:urlshortener:local 
    container_name: urlshortener
    restart: unless-stopped
    ports:
      - "8080:8080"
    volumes:
      - ./routes.txt:/app/routes.txt:ro
```
