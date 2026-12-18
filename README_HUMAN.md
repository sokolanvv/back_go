In the root folder include .env file and ./certs directory

Failing to do so failes the docker compose up and go run .

.env file contains:

```env
POSTGRES_DB=<app_db>
POSTGRES_USER=<app_user>
POSTGRES_PASSWORD=<app_password>

DATABASE_URL=postgres://<app_user>:<app_password>@localhost:5432/<app_db>?sslmode=<disable|require|verify-full><&verify-full:sslrootcert=./certs/root.crt>
```

In production sslmode has to be verify-full for that to work first we need to create certificates and keys in certs folder

```bash
mkdir -p certs && cd certs

openssl req -new -x509 -days 3650 -nodes -text -out root.crt -keyout root.key -subj "/CN=root-ca"

openssl req -new -nodes -text -out server.csr -keyout server.key -subj "/CN=tdb"

cat > server.tmp << 'EOF'
subjectAltName=DNS:localhost,DNS:tdb,IP:127.0.0.1
EOF

openssl x509 -req -in server.csr -text -days 365 -CA root.crt -CAKey root.key -CAcreateserial -extfile server.tmp -out server.crt

chmod 600 server.key root.key
chmod 644 server.crt root.crt

rm server.csr server.tmp
cd ..
```

Also need to include sslrootcert at the end of the DB URI connection.

Obviuosly need docker engine and docker compose on the system
After installation add $USER to docker group so the user can docker compose up -d

```bash
sudo usermod -aG docker $USER
newgrp docker
```

To start the container:
```bash
docker compose up -d
```

To stop:
```bash
docker compose down 
```

To stop and wipe the DB data:
```bash
docker compose down -v
```