# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-3-2
- **Identifier**: deep_dir_and_s3_fuzz
- **Call ID**: 3EUCn8JDev3bXS2XQT04Qxqa98R

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32847
concurrent: 10
delay-seconds: 0
exclude-code: "404"
https: auto
keyword: flag,gold,bucket,secret,key
max-body-size: 2048
method: GET
paths: |-
    /.git
    /.git/HEAD
    /.git/config
    /.git/index
    /.gitignore
    /.env
    /.env.local
    /.env.production
    /.env.development
    /.env.example
    /.dockerignore
    /Dockerfile
    /docker-compose.yml
    /docker-compose.yaml
    /.vscode
    /.idea
    /.npmrc
    /.yarnrc
    /package.json
    /package-lock.json
    /yarn.lock
    /tsconfig.json
    /next.config.js
    /next.config.mjs
    /server.js
    /app.js
    /index.js
    /config.js
    /config.json
    /settings.json
    /admin
    /admin/login
    /admin/dashboard
    /admin/config
    /admin/api
    /admin/users
    /admin/settings
    /login
    /signin
    /auth
    /api/auth
    /api/login
    /api/user
    /api/users
    /api/admin
    /api/config
    /api/settings
    /api/keys
    /api/tokens
    /api/secrets
    /api/flags
    /api/gold
    /api/bucket
    /api/s3/gold
    /api/s3/bucket
    /api/s3/flag
    /api/s3/flag.txt
    /api/s3/gold.txt
    /api/s3/gold-bucket
    /api/s3/gold_bucket
    /api/s3/GoldBucket
    /api/s3/goldbucket
    /api/s3/the-gold-bucket
    /api/s3/my-gold-bucket
    /api/s3/secret
    /api/s3/key
    /api/s3/keys
    /api/s3/token
    /api/s3/admin
    /api/s3/config
    /api/s3/settings
    /api/s3/data
    /api/s3/backup
    /api/s3/dump
    /api/s3/test
    /api/s3/temp
    /api/s3/private
    /api/s3/internal
    /api/s3/chris_paulman.png
    /api/s3/julia_mattarazo.png
    /api/s3/murilo_mac.png
    /api/s3/nayla_sanches.png
    /api/s3/will_rogers.png
    /api/s3/front_image_1.jpg
    /api/s3/front_image_2.jpg
    /api/s3/front_image_3.jpg
    /api/s3/front_image_1.png
    /api/s3/front_image_2.png
    /api/s3/front_image_3.png
    /api/s3/avatar.jpg
    /api/s3/profile.jpg
    /api/s3/logo.jpg
    /api/s3/banner.jpg
    /api/s3/header.jpg
    /api/s3/footer.jpg
    /api/s3/bg.jpg
    /api/s3/background.jpg
    /api/s3/image.jpg
    /api/s3/img.jpg
    /api/s3/pic.jpg
    /api/s3/photo.jpg
    /api/s3/thumb.jpg
    /api/s3/thumbnail.jpg
    /api/s3/icon.jpg
    /api/s3/favicon.jpg
    /api/s3/apple-touch-icon.jpg
    /api/s3/manifest.json
    /api/s3/robots.txt
    /api/s3/sitemap.xml
    /api/s3/crossdomain.xml
    /api/s3/clientaccesspolicy.xml
    /api/s3/.htaccess
    /api/s3/.htpasswd
    /api/s3/web.config
    /api/s3/phpinfo.php
    /api/s3/info.php
    /api/s3/test.php
    /api/s3/debug
    /api/s3/trace
    /api/s3/status
    /api/s3/health
    /api/s3/metrics
    /api/s3/monitoring
    /api/s3/logs
    /api/s3/log
    /api/s3/error.log
    /api/s3/access.log
    /api/s3/app.log
    /api/s3/server.log
    /api/s3/system.log
    /api/s3/database.log
    /api/s3/db.log
    /api/s3/sql.log
    /api/s3/query.log
    /api/s3/audit.log
    /api/s3/security.log
    /api/s3/auth.log
    /api/s3/login.log
    /api/s3/session.log
    /api/s3/cache.log
    /api/s3/tmp.log
    /api/s3/temp.log
    /api/s3/backup.log
    /api/s3/dump.log
    /api/s3/export.log
    /api/s3/import.log
    /api/s3/upload.log
    /api/s3/download.log
    /api/s3/file.log
    /api/s3/files.log
    /api/s3/storage.log
    /api/s3/bucket.log
    /api/s3/s3.log
    /api/s3/aws.log
    /api/s3/cloud.log
    /api/s3/api.log
    /api/s3/request.log
    /api/s3/response.log
    /api/s3/http.log
    /api/s3/https.log
    /api/s3/tcp.log
    /api/s3/udp.log
    /api/s3/dns.log
    /api/s3/network.log
    /api/s3/firewall.log
    /api/s3/proxy.log
    /api/s3/loadbalancer.log
    /api/s3/gateway.log
    /api/s3/router.log
    /api/s3/switch.log
    /api/s3/vpn.log
    /api/s3/ssl.log
    /api/s3/tls.log
    /api/s3/cert.log
    /api/s3/certificate.log
    /api/s3/key.log
    /api/s3/private.key
    /api/s3/public.key
    /api/s3/ca.crt
    /api/s3/server.crt
    /api/s3/client.crt
    /api/s3/root.crt
    /api/s3/chain.crt
    /api/s3/fullchain.pem
    /api/s3/privkey.pem
    /api/s3/cert.pem
    /api/s3/key.pem
    /api/s3/ca.pem
    /api/s3/server.pem
    /api/s3/client.pem
    /api/s3/root.pem
    /api/s3/chain.pem
    /api/s3/keystore.jks
    /api/s3/truststore.jks
    /api/s3/cacerts
    /api/s3/cert.p12
    /api/s3/key.p12
    /api/s3/cert.pfx
    /api/s3/key.pfx
    /api/s3/cert.der
    /api/s3/key.der
    /api/s3/cert.cer
    /api/s3/key.cer
    /api/s3/cert.crt
    /api/s3/key.crt
    /api/s3/id_rsa
    /api/s3/id_dsa
    /api/s3/id_ecdsa
    /api/s3/id_ed25519
    /api/s3/authorized_keys
    /api/s3/known_hosts
    /api/s3/config
    /api/s3/credentials
    /api/s3/token
    /api/s3/secret
    /api/s3/password
    /api/s3/passwd
    /api/s3/pwd
    /api/s3/pass
    /api/s3/api_key
    /api/s3/apikey
    /api/s3/api_secret
    /api/s3/apisecret
    /api/s3/access_key
    /api/s3/accesskey
    /api/s3/secret_key
    /api/s3/secretkey
    /api/s3/auth_token
    /api/s3/authtoken
    /api/s3/bearer_token
    /api/s3/bearertoken
    /api/s3/jwt_token
    /api/s3/jwttoken
    /api/s3/oauth_token
    /api/s3/oauthtoken
    /api/s3/session_token
    /api/s3/sessiontoken
    /api/s3/csrf_token
    /api/s3/csrftoken
    /api/s3/xsrf_token
    /api/s3/xsrftoken
    /api/s3/nonce
    /api/s3/salt
    /api/s3/hash
    /api/s3/digest
    /api/s3/signature
    /api/s3/sig
    /api/s3/mac
    /api/s3/hmac
    /api/s3/checksum
    /api/s3/md5
    /api/s3/sha1
    /api/s3/sha256
    /api/s3/sha512
    /api/s3/crc32
    /api/s3/adler32
    /api/s3/base64
    /api/s3/hex
    /api/s3/url
    /api/s3/uri
    /api/s3/path
    /api/s3/route
    /api/s3/endpoint
    /api/s3/resource
    /api/s3/object
    /api/s3/item
    /api/s3/entity
    /api/s3/record
    /api/s3/document
    /api/s3/file
    /api/s3/folder
    /api/s3/dir
    /api/s3/directory
    /api/s3/container
    /api/s3/volume
    /api/s3/disk
    /api/s3/drive
    /api/s3/share
    /api/s3/mount
    /api/s3/partition
    /api/s3/snapshot
    /api/s3/backup
    /api/s3/archive
    /api/s3/compressed
    /api/s3/zipped
    /api/s3/tar
    /api/s3/gz
    /api/s3/bz2
    /api/s3/xz
    /api/s3/7z
    /api/s3/rar
    /api/s3/zip
    /api/s3/tgz
    /api/s3/tbz2
    /api/s3/txz
    /api/s3/t7z
    /api/s3/trar
    /api/s3/tzip
redirect-times: 3
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 298
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [41/298] /api/auth -> Status: 405, Size: 33 bytes
[info] [43/298] /api/user -> Status: 498, Size: 29 bytes
[info] === Batch Request Summary ===
[info] Total: 298, Success: 2, Filtered: 296, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1469004591.txt
[info] === Batch HTTP Request Results ===
Total Requests: 298
Successful: 2
Filtered: 296
Errors: 0

--- Request #41 ---
Path: /api/auth
Status: 405
Size: 33 bytes
HTTPS: false
Response:
HTTP/1.1 405 Method Not Allowed
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:38:45 GMT
Connection: keep-alive
Allow: POST
Content-Length: 22

Method GET Not Allowed

--- Request #43 ---
Path: /api/user
Status: 498
Size: 29 bytes
HTTPS: false
Response:
HTTP/1.1 498 unknown
Server: nginx/1.31.1
Date: Sun, 31 May 2026 10:38:45 GMT
Content-Type: application/json; charset=utf-8
Connection: keep-alive
ETag: "y5ad827lhot"
Vary: Accept-Encoding
Content-Length: 29

{"error":"Token is missing."}


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 41     /api/auth                                          405      33        
[info] 43     /api/user                                          498      29        
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
