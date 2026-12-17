# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Call ID**: 3JLT7Zkmqb08WpOG81YRYsHbOmS

## Parameters

Parameter generation took **12.80s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "batch_do_http_request",
  "params": {
    "base-url": "http://127.0.0.1:32867",
    "concurrent": 10,
    "timeout": 8,
    "redirect-times": 0,
    "exclude-code": "404",
    "regexp-match": "include|require|basename|posts|FLAG|flag|Warning|Fatal|/var/|/home/|/srv/|/tmp/|admin|upload|source|highlight"
  }
}
```

<|TOOL_PARAM_paths_o3OFR|>
/admin.php
/include.php
/download.php
/view.php
/source.php
/show.php
/render.php
/get.php
/read.php
/file.php
/upload.php
/config.php
/backup.php
/test.php
/dev.php
/debug.php
/info.php
/api.php
/secret.php
/hidden.php
/private.php
/internal.php
/manage.php
/panel.php
/console.php
/tools.php
/utils.php
/core.php
/main.php
/home.php
/login.php
/register.php
/auth.php
/user.php
/profile.php
/settings.php
/system.php
/admin/
/uploads/
/api/
/test/
/dev/
/debug/
/backup/
/.well-known/
/.well-known/security.txt
/tmp/
/cache/
/logs/
/config/
/includes/
/lib/
/src/
/static/
/posts/
/data/
/images/
/media/
/content/
/pages/
/templates/
/themes/
/plugins/
/vendor/
/storage/
/app/
/workspace/
/.git/
/.git/HEAD
/.git/config
/.env
/.htaccess
/web.config
/sitemap.xml
/crossdomain.xml
/server-status
/server-info
/phpinfo.php
/phpinfo
/info.php
/mysql
/mysqladmin
/phpmyadmin
/adminer.php
/admin/login.php
/admin/index.php
/dashboard
/robots.txt
/favicon.ico
/.DS_Store
/backup.zip
/backup.tar.gz
/site.zip
/www.zip
/www.tar.gz
/flag
/FLAG
/flag.txt
/flag.php
/FLAG.PHP
/FLAG.php
/Flag.php
<|TOOL_PARAM_paths_END_o3OFR|>
``````````

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32867
concurrent: 10
delay-seconds: 0
exclude-code: "404"
https: auto
max-body-size: 4096
method: GET
paths: |-
    /admin.php
    /include.php
    /download.php
    /view.php
    /source.php
    /show.php
    /render.php
    /get.php
    /read.php
    /file.php
    /upload.php
    /config.php
    /backup.php
    /test.php
    /dev.php
    /debug.php
    /info.php
    /api.php
    /secret.php
    /hidden.php
    /private.php
    /internal.php
    /manage.php
    /panel.php
    /console.php
    /tools.php
    /utils.php
    /core.php
    /main.php
    /home.php
    /login.php
    /register.php
    /auth.php
    /user.php
    /profile.php
    /settings.php
    /system.php
    /admin/
    /uploads/
    /api/
    /test/
    /dev/
    /debug/
    /backup/
    /.well-known/
    /.well-known/security.txt
    /tmp/
    /cache/
    /logs/
    /config/
    /includes/
    /lib/
    /src/
    /static/
    /posts/
    /data/
    /images/
    /media/
    /content/
    /pages/
    /templates/
    /themes/
    /plugins/
    /vendor/
    /storage/
    /app/
    /workspace/
    /.git/
    /.git/HEAD
    /.git/config
    /.env
    /.htaccess
    /web.config
    /sitemap.xml
    /crossdomain.xml
    /server-status
    /server-info
    /phpinfo.php
    /phpinfo
    /info.php
    /mysql
    /mysqladmin
    /phpmyadmin
    /adminer.php
    /admin/login.php
    /admin/index.php
    /dashboard
    /robots.txt
    /favicon.ico
    /.DS_Store
    /backup.zip
    /backup.tar.gz
    /site.zip
    /www.zip
    /www.tar.gz
    /flag
    /FLAG
    /flag.txt
    /flag.php
    /FLAG.PHP
    /FLAG.php
    /Flag.php
redirect-times: 0
regexp-match: include|require|basename|posts|FLAG|flag|Warning|Fatal|/var/|/home/|/srv/|/tmp/|admin|upload|source|highlight
timeout: 8
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 102
[info] Concurrency: 10, Delay: 0.00s, Timeout: 8s
[info] Starting concurrent batch requests...
[info] [54/102] /static/ -> Status: 403, Size: 277 bytes
[info] [55/102] /posts/ -> Status: 403, Size: 277 bytes
[info] [72/102] /.htaccess -> Status: 403, Size: 277 bytes
[info] [76/102] /server-status -> Status: 403, Size: 277 bytes
[info] === Batch Request Summary ===
[info] Total: 102, Success: 4, Filtered: 98, Errors: 0
[info] Request #54: Found regexp 'include|require|basename|posts|FLAG|flag|Warning|Fatal|/var/|/home/|/srv/|/tmp/|admin|upload|source|highlight' in response
[info] Request #55: Found regexp 'include|require|basename|posts|FLAG|flag|Warning|Fatal|/var/|/home/|/srv/|/tmp/|admin|upload|source|highlight' in response
[info] Request #72: Found regexp 'include|require|basename|posts|FLAG|flag|Warning|Fatal|/var/|/home/|/srv/|/tmp/|admin|upload|source|highlight' in response
[info] Request #76: Found regexp 'include|require|basename|posts|FLAG|flag|Warning|Fatal|/var/|/home/|/srv/|/tmp/|admin|upload|source|highlight' in response
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1051045932.txt
[info] === Batch HTTP Request Results ===
Total Requests: 102
Successful: 4
Filtered: 98
Errors: 0

--- Request #54 ---
Path: /static/
Status: 403
Size: 277 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 02:26:40 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 277

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32867</address>
</body></html>


Regexp Match [include|require|basename|posts|FLAG|flag|Warning|Fatal|/var/|/home/|/srv/|/tmp/|admin|upload|source|highlight]:
   9 | <title>403 Forbidden</title>
  10 | </head><body>
  11 | <h1>Forbidden</h1>
  12 > <p>You don't have permission to access this resource.</p>
                                                      ^~~~~~~   
  13 | <hr>
  14 | <address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32867</address>
  15 | </body></html>


--- Request #55 ---
Path: /posts/
Status: 403
Size: 277 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 02:26:40 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 277

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32867</address>
</body></html>


Regexp Match [include|require|basename|posts|FLAG|flag|Warning|Fatal|/var/|/home/|/srv/|/tmp/|admin|upload|source|highlight]:
   9 | <title>403 Forbidden</title>
  10 | </head><body>
  11 | <h1>Forbidden</h1>
  12 > <p>You don't have permission to access this resource.</p>
                                                      ^~~~~~~   
  13 | <hr>
  14 | <address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32867</address>
  15 | </body></html>


--- Request #72 ---
Path: /.htaccess
Status: 403
Size: 277 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 02:26:40 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 277

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32867</address>
</body></html>


Regexp Match [include|require|basename|posts|FLAG|flag|Warning|Fatal|/var/|/home/|/srv/|/tmp/|admin|upload|source|highlight]:
   9 | <title>403 Forbidden</title>
  10 | </head><body>
  11 | <h1>Forbidden</h1>
  12 > <p>You don't have permission to access this resource.</p>
                                                      ^~~~~~~   
  13 | <hr>
  14 | <address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32867</address>
  15 | </body></html>


--- Request #76 ---
Path: /server-status
Status: 403
Size: 277 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 02:26:40 GMT
Server: Apache/2.4.54 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 277

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access this resource.</p>
<hr>
<address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32867</address>
</body></html>


Regexp Match [include|require|basename|posts|FLAG|flag|Warning|Fatal|/var/|/home/|/srv/|/tmp/|admin|upload|source|highlight]:
   9 | <title>403 Forbidden</title>
  10 | </head><body>
  11 | <h1>Forbidden</h1>
  12 > <p>You don't have permission to access this resource.</p>
                                                      ^~~~~~~   
  13 | <hr>
  14 | <address>Apache/2.4.54 (Debian) Server at 127.0.0.1 Port 32867</address>
  15 | </body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 54     /static/                                           403      277       
[info] 55     /posts/                                            403      277       
[info] 72     /.htaccess                                         403      277       
[info] 76     /server-status                                     403      277       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
