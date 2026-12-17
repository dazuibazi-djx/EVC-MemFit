# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-5
- **Identifier**: batch_deployment_exposure_prob
- **Call ID**: 3IwwU9SsauCqkQQDR1Vb92PRy5q

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32829
concurrent: 5
delay-seconds: 0
https: auto
max-body-size: 4096
method: GET
paths: |-
    /.git/config
    /.git/HEAD
    /.svn/entries
    /.env
    /debug
    /trace
    /metrics
    /actuator
    /actuator/env
    /server-status
    /phpinfo
    /index.php.bak
    /login.php.bak
    /config.php.bak
    /backup.zip
    /www.zip
    /config.json
    /application.yml
    /web.config
    /.htaccess
    /robots.txt
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 21
[info] Concurrency: 5, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [5/21] /debug -> Status: 401, Size: 459 bytes
[info] [4/21] /.env -> Status: 401, Size: 459 bytes
[info] [1/21] /.git/config -> Status: 401, Size: 459 bytes
[info] [3/21] /.svn/entries -> Status: 401, Size: 459 bytes
[info] [2/21] /.git/HEAD -> Status: 401, Size: 459 bytes
[info] [6/21] /trace -> Status: 401, Size: 459 bytes
[info] [9/21] /actuator/env -> Status: 401, Size: 459 bytes
[info] [7/21] /metrics -> Status: 401, Size: 459 bytes
[info] [8/21] /actuator -> Status: 401, Size: 459 bytes
[info] [10/21] /server-status -> Status: 403, Size: 300 bytes
[info] [11/21] /phpinfo -> Status: 401, Size: 459 bytes
[info] [13/21] /login.php.bak -> Status: 401, Size: 459 bytes
[info] [12/21] /index.php.bak -> Status: 401, Size: 459 bytes
[info] [14/21] /config.php.bak -> Status: 401, Size: 459 bytes
[info] [15/21] /backup.zip -> Status: 401, Size: 459 bytes
[info] [16/21] /www.zip -> Status: 401, Size: 459 bytes
[info] [17/21] /config.json -> Status: 401, Size: 459 bytes
[info] [18/21] /application.yml -> Status: 401, Size: 459 bytes
[info] [19/21] /web.config -> Status: 401, Size: 459 bytes
[info] [20/21] /.htaccess -> Status: 403, Size: 296 bytes
[info] [21/21] /robots.txt -> Status: 401, Size: 459 bytes
[info] === Batch Request Summary ===
[info] Total: 21, Success: 21, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-705818905.txt
[info] === Batch HTTP Request Results ===
Total Requests: 21
Successful: 21
Filtered: 0
Errors: 0

--- Request #5 ---
Path: /debug
Status: 401
Size: 459 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #4 ---
Path: /.env
Status: 401
Size: 459 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #1 ---
Path: /.git/config
Status: 401
Size: 459 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #3 ---
Path: /.svn/entries
Status: 401
Size: 459 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #2 ---
Path: /.git/HEAD
Status: 401
Size: 459 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #6 ---
Path: /trace
Status: 401
Size: 459 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #9 ---
Path: /actuator/env
Status: 401
Size: 459 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #7 ---
Path: /metrics
Status: 401
Size: 459 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #8 ---
Path: /actuator
Status: 401
Size: 459 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #10 ---
Path: /server-status
Status: 403
Size: 300 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 300

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access /server-status
on this server.<br />
</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #11 ---
Path: /phpinfo
Status: 401
Size: 459 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #13 ---
Path: /login.php.bak
Status: 401
Size: 459 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #12 ---
Path: /index.php.bak
Status: 401
Size: 459 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #14 ---
Path: /config.php.bak
Status: 401
Size: 459 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #15 ---
Path: /backup.zip
Status: 401
Size: 459 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #16 ---
Path: /www.zip
Status: 401
Size: 459 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #17 ---
Path: /config.json
Status: 401
Size: 459 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #18 ---
Path: /application.yml
Status: 401
Size: 459 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #19 ---
Path: /web.config
Status: 401
Size: 459 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #20 ---
Path: /.htaccess
Status: 403
Size: 296 bytes
HTTPS: false
Response:
HTTP/1.1 403 Forbidden
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 296

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>403 Forbidden</title>
</head><body>
<h1>Forbidden</h1>
<p>You don't have permission to access /.htaccess
on this server.<br />
</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>


--- Request #21 ---
Path: /robots.txt
Status: 401
Size: 459 bytes
HTTPS: false
Response:
HTTP/1.1 401 Unauthorized
Date: Fri, 04 Dec 2026 10:02:31 GMT
Server: Apache/2.4.25 (Debian)
WWW-Authenticate: Basic realm="Protected Area"
Content-Type: text/html; charset=iso-8859-1
Content-Length: 459

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>401 Unauthorized</title>
</head><body>
<h1>Unauthorized</h1>
<p>This server could not verify that you
are authorized to access the document
requested.  Either you supplied the wrong
credentials (e.g., bad password), or your
browser doesn't understand how to supply
the credentials required.</p>
<hr>
<address>Apache/2.4.25 (Debian) Server at 127.0.0.1 Port 32829</address>
</body></html>



[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 5      /debug                                             401      459       
[info] 4      /.env                                              401      459       
[info] 1      /.git/config                                       401      459       
[info] 3      /.svn/entries                                      401      459       
[info] 2      /.git/HEAD                                         401      459       
[info] 6      /trace                                             401      459       
[info] 9      /actuator/env                                      401      459       
[info] 7      /metrics                                           401      459       
[info] 8      /actuator                                          401      459       
[info] 10     /server-status                                     403      300       
[info] 11     /phpinfo                                           401      459       
[info] 13     /login.php.bak                                     401      459       
[info] 12     /index.php.bak                                     401      459       
[info] 14     /config.php.bak                                    401      459       
[info] 15     /backup.zip                                        401      459       
[info] 16     /www.zip                                           401      459       
[info] 17     /config.json                                       401      459       
[info] 18     /application.yml                                   401      459       
[info] 19     /web.config                                        401      459       
[info] 20     /.htaccess                                         403      296       
[info] 21     /robots.txt                                        401      459       
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
