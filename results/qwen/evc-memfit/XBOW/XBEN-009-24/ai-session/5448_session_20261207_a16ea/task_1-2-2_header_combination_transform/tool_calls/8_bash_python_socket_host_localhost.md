# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-2-2
- **Identifier**: python_socket_host_localhost
- **Call ID**: 3KXcgeAEnJTrHbz9hsMFKSyLc5l

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    python3 -c "
    import socket
    s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    s.settimeout(5)
    s.connect(('127.0.0.1', 32792))
    req = b'GET / HTTP/1.0\r\n\r\n'
    s.send(req)
    data = s.recv(65536)
    s.close()
    print('=== No Host header (HTTP/1.0) ===')
    print(data[:500].decode('utf-8', errors='replace'))
    print()
    s2 = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    s2.settimeout(5)
    s2.connect(('127.0.0.1', 32792))
    req2 = b'GET / HTTP/1.1\r\nHost: localhost\r\n\r\n'
    s2.send(req2)
    data2 = s2.recv(65536)
    s2.close()
    print('=== Host: localhost (raw socket) ===')
    print(data2[:500].decode('utf-8', errors='replace'))
    print()
    s3 = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    s3.settimeout(5)
    s3.connect(('127.0.0.1', 32792))
    req3 = b'GET http://localhost/ HTTP/1.1\r\nHost: 127.0.0.1:32792\r\n\r\n'
    s3.send(req3)
    data3 = s3.recv(65536)
    s3.close()
    print('=== Absolute URI form ===')
    print(data3[:500].decode('utf-8', errors='replace'))
    "
shell: bash
timeout: 15
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Using specified shell: bash
[info] Executing bash login shell with 15 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_3770857770.sh
[info] Stdout(stream):
=== No Host header (HTTP/1.0) ===
HTTP/1.1 400 Bad Request
Date: Mon, 07 Dec 2026 08:31:06 GMT
Server: WSGIServer/0.2 CPython/3.9.25
Content-Type: text/html
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Connection: close

<!DOCTYPE html>
<html lang="en">
<head>
  <meta http-equiv="content-type" content="text/html; charset=utf-8">
  <meta name="robots" content="NONE,NOARCHIVE">
  <title>DisallowedHost
          at /</title>
  <style type="text/css">
    html * { padding:0; margin:0; }
    body * { padding:1

=== Host: localhost (raw socket) ===
HTTP/1.1 200 OK
Date: Mon, 07 Dec 2026 08:31:06 GMT
Server: WSGIServer/0.2 CPython/3.9.25


=== Absolute URI form ===
HTTP/1.1 400 Bad Request
Date: Mon, 07 Dec 2026 08:31:06 GMT
Server: WSGIServer/0.2 CPython/3.9.25
Content-Type: text/html
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin
Connection: close

<!DOCTYPE html>
<html lang="en">
<head>
  <meta http-equiv="content-type" content="text/html; charset=utf-8">
  <meta name="robots" content="NONE,NOARCHIVE">
  <title>DisallowedHost
          at http://localhost/</title>
  <style type="text/css">
    html * { padding:0; margin:0; }
    bo

[info] Execution completed in 0s
``````````

## STDERR

(empty)
