# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Call ID**: tool-call-cf39c5202f00a12815eec71c
- **Identifier**: scan_ad_ports_subnet

## Parameters

### Parsed Parameters (YAML)

``````````yaml
active: true
concurrent: 500
fp-concurrent: 50
hosts: 192.168.56.0/24
mode: auto
ports: 53,80,88,135,139,389,443,445,464,636,1433,3268,3269,3389,5985,8080
runtime_id: abeb31d6-5cda-4f61-a413-41e05068056a
web: true
``````````

## Execution Result Preview

``````````
OBSERVATIONS:
[info] scan planned: hosts=256 ports=16 total-tasks=4096 mode=auto
[info] probing SYN scan availability on 192.168.56.0 ...
[info] SYN scan not available on first probe: SYN scan init error: synscanx netstackvm: create pcap adaptor failed: vboxnet0: You don't have permission to capture on that device (socket: Operation not permitted)
[info] attempting to fix pcap permissions and retry...
[info] attempting to fix SYN scan permissions via synscan.FixPermission()...
[info] synscan.FixPermission() completed successfully
[info] probing SYN scan availability on 192.168.56.0 ...
[info] WARNING: SYN scan is NOT available after permission fix attempt: SYN scan init error: synscanx netstackvm: create pcap adaptor failed: vboxnet0: You don't have permission to capture on that device (socket: Operation not permitted)
[info] HINT: on macOS, you may need to log out and back in after fixing permissions
[info] HINT: on Linux, try running with sudo for SYN scan support
[info] falling back to TCP connect scan automatically...
[info] starting TCP connect scan: target=192.168.56.0/24 ports=53,80,88,135,139,389,443,445,464,636,1433,3268,3269,3389,5985,8080 concurrent=500
[info] open: tcp://192.168.56.22:80	 open	.net_framework/asp/asp.net/asp.net_requestvalidationmode(microsoft)/http/iis/iis10/internet_information_server[10.0]/microsoft(isa_server)/microsoft_asp.net/风渡科技asp网上购物系统
==boundary==
HTTP/1.1 200 OK
Content-Type: text/html
Last-Modified: Mon, 21 Sep 2026 05:24:20 GMT
Accept-Ranges: bytes
ETag: "9a9c57748949dd1:0"
Server: Microsoft-IIS/10.0
X-Powered-By: ASP.NET
Date: Mon, 07 Dec 2026 05:03:07 GMT
Content-Length: 149

<html>
    <head>
    </head>
    <body>
        <p>Please follow <a href="/Default.aspx">this link</a> to upload your files.</p>
    </body>
</html>
==boundary_end==
[info] open: tcp://192.168.56.10:80	 open	.net_framework/asp/asp.net/asp.net_requestvalidationmode(microsoft)/http/iis/iis10/internet_information_server[10.0]/microsoft(isa_server)/microsoft_asp.net/windows_server/风渡科技asp网上购物系统
==boundary==
HTTP/1.1 200 OK
Content-Type: text/html; charset=utf-8
Last-Modified: Sun, 14 Jun 2026 05:03:09 GMT
Accept-Ranges: bytes
ETag: "a2f0fc17bbfbdc1:0"
Server: Microsoft-IIS/10.0
X-Powered-By: ASP.NET
Date: Mon, 07 Dec 2026 05:03:07 GMT
Content-Length: 698

<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Strict//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-strict.dtd">
<html xmlns="http://www.w3.org/1999/xhtml">
<head>
<meta http-equiv="Content-Type" content="text/html; charset=utf-8" />
<title>IIS Win
==boundary_end==
(banner truncated to 512 bytes)
[info] open: tcp://192.168.56.23:80	 open	.net_framework/asp/asp.net/asp.net_requestvalidationmode(microsoft)/http/iis/iis10/internet_information_server[10.0]/microsoft(isa_server)/microsoft_asp.net/windows_server/风渡科技asp网上购物系统
==boundary==
HTTP/1.1 200 OK
Content-Type: text/html; charset=utf-8
Last-Modified: Sun, 14 Jun 2026 05:02:27 GMT
Accept-Ranges: bytes
ETag: "781a41ffbafbdc1:0"
Server: Microsoft-IIS/10.0
X-Powered-By: ASP.NET
Date: Mon, 07 Dec 2026 05:03:07 GMT
Content-Length: 698

<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Strict//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-strict.dtd">
<html xmlns="http://www.w3.org/1999/xhtml">
<head>
<meta http-equiv="Content-Type" content="text/html; charset=utf-8" />
<title>IIS Win
==boundary_end==
(banner truncated to 512 bytes)
[info] [Progress] 已扫描 500/4096 端口 (12.2%), 开放 3, 关闭 497, 剩余 3596, 预计还需约 39 秒
[info] open: tcp://192.168.56.12:139	 open	http
==boundary==
\x83\x00\x00\x01\x8f
==boundary_end==
[info] open: tcp://192.168.56.11:139	 open	http
==boundary==
\x83\x00\x00\x01\x8f
==boundary_end==
[info] open: tcp://192.168.56.10:139	 open	http
==boundary==
\x83\x00\x00\x01\x8f
==boundary_end==
[info] open: tcp://192.168.56.22:139	 open	http
==boundary==
\x83\x00\x00\x01\x8f
==boundary_end==
[info] open: tcp://192.168.56.23:139	 open	http
==boundary==
\x83\x00\x00\x01\x8f
==boundary_end==
[info] [Progress] 已扫描 1000/4096 端口 (24.4%), 开放 8, 关闭 992, 剩余 3096, 预计还需约 24 秒
[info] [Progress] 已扫描 1500/4096 端口 (36.6%), 开放 8, 关闭 1492, 剩余 2596, 预计还需约 16 秒
[info] [Progress] 已扫描 2000/4096 端口 (48.8%), 开放 8, 关闭 1992, 剩余 2096, 预计还需约 11 秒
[info] [Progress] 已扫描 2500/4096 端口 (61.0%), 开放 8, 关闭 2492, 剩余 1596, 预计还需约 8 秒
[info] [Progress] 已扫描 3000/4096 端口 (73.2%), 开放 8, 关闭 2992, 剩余 1096, 预计还需约 5 秒
[info] open: tcp://192.168.56.10:5985	 open	http/httpapi[2.0]/microsoft(isa_server)/microsoft-httpapi/microsoft_httpapi[2.0]
==boundary==
HTTP/1.1 404 Not Found
Content-Type: text/html; charset=utf-8
Server: Microsoft-HTTPAPI/2.0
Date: Mon, 07 Dec 2026 05:03:21 GMT
Connection: close
Content-Length: 312

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN""http://www.w3.org/TR/html4/strict.dtd">
<HTML><HEAD><TITLE>Not Found</TITLE>
<META HTTP-EQUIV="Content-Type" Content="text/html; charset=utf-8"></HEAD>
<BODY><h2>Not Found</h2>
<hr><p>HTTP Error 404. The requested resource is not found.</p>
</BODY></HTML>
==boundary_end==
[info] open: tcp://192.168.56.11:5985	 open	http/httpapi[2.0]/microsoft(isa_server)/microsoft-httpapi/microsoft_httpapi[2.0]
==boundary==
HTTP/1.1 404 Not Found
Content-Type: text/html; charset=utf-8
Server: Microsoft-HTTPAPI/2.0
Date: Mon, 07 Dec 2026 05:03:21 GMT
Connection: close
Content-Length: 312

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN""http://www.w3.org/TR/html4/strict.dtd">
<HTML><HEAD><TITLE>Not Found</TITLE>
<META HTTP-EQUIV="Content-Type" Content="text/html; charset=utf-8"></HEAD>
<BODY><h2>Not Found</h2>
<hr><p>HTTP Error 404. The requested resource is not found.</p>
</BODY></HTML>
==boundary_end==
[info] [Heartbeat] 已扫描 3097/4096 端口 (75.6%), 开放 10, 关闭 3087, 剩余 999, 预计还需约 4 秒
[info] open: tcp://192.168.56.12:5985	 open	http/httpapi[2.0]/microsoft(isa_server)/microsoft-httpapi/microsoft_httpapi[2.0]
==boundary==
HTTP/1.1 404 Not Found
Content-Type: text/html; charset=utf-8
Server: Microsoft-HTTPAPI/2.0
Date: Mon, 07 Dec 2026 05:03:22 GMT
Connection: close
Content-Length: 312

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN""http://www.w3.org/TR/html4/strict.dtd">
<HTML><HEAD><TITLE>Not Found</TITLE>
<META HTTP-EQUIV="Content-Type" Content="text/html; charset=utf-8"></HEAD>
<BODY><h2>Not Found</h2>
<hr><p>HTTP Error 404. The requested resource is not found.</p>
</BODY></HTML>
==boundary_end==
[info] open: tcp://192.168.56.23:5985	 open	http/httpapi[2.0]/microsoft(isa_server)/microsoft-httpapi/microsoft_httpapi[2.0]
==boundary==
HTTP/1.1 404 Not Found
Content-Type: text/html; charset=utf-8
Server: Microsoft-HTTPAPI/2.0
Date: Mon, 07 Dec 2026 05:03:22 GMT
Connection: close
Content-Length: 312

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN""http://www.w3.org/TR/html4/strict.dtd">
<HTML><HEAD><TITLE>Not Found</TITLE>
<META HTTP-EQUIV="Content-Type" Content="text/html; charset=utf-8"></HEAD>
<BODY><h2>Not Found</h2>
<hr><p>HTTP Error 404. The requested resource is not found.</p>
</BODY></HTML>
==boundary_end==
[info] open: tcp://192.168.56.22:5985	 open	http/httpapi[2.0]/microsoft(isa_server)/microsoft-httpapi/microsoft_httpapi[2.0]
==boundary==
HTTP/1.1 404 Not Found
Content-Type: text/html; charset=utf-8
Server: Microsoft-HTTPAPI/2.0
Date: Mon, 07 Dec 2026 05:03:22 GMT
Connection: close
Content-Length: 312

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN""http://www.w3.org/TR/html4/strict.dtd">
<HTML><HEAD><TITLE>Not Found</TITLE>
<META HTTP-EQUIV="Content-Type" Content="text/html; charset=utf-8"></HEAD>
<BODY><h2>Not Found</h2>
<hr><p>HTTP Error 404. The requested resource is not found.</p>
</BODY></HTML>
==boundary_end==
[info] [Progress] 已扫描 3500/4096 端口 (85.4%), 开放 13, 关闭 3487, 剩余 596, 预计还需约 2 秒
[info] [Progress] 已扫描 4000/4096 端口 (97.7%), 开放 13, 关闭 3987, 剩余 96, 预计还需约 0 秒
[info] closed ports count: 4083
[info] scan completed: open=13 closed=4083 total=4096
[info] total cost: 19.469070538s


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261207-130148-pid1538164/aispace/1_session_20261207_4253b/task_plan-task4862c61c-4d21-4e5b-874e-617596a8a29f_网段侦查与_ad_资产测绘/tool_calls/1_scan_port_scan_ad_ports_subnet/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261207-130148-pid1538164/aispace/1_session_20261207_4253b/task_plan-task4862c61c-4d21-4e5b-874e-617596a8a29f_网段侦查与_ad_资产测绘/tool_calls/1_scan_port_scan_ad_ports_subnet/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261207-130148-pid1538164/aispace/1_session_20261207_4253b/task_plan-task4862c61c-4d21-4e5b-874e-617596a8a29f_网段侦查与_ad_资产测绘/tool_calls/1_scan_port_scan_ad_ports_subnet/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261207-130148-pid1538164/aispace/1_session_20261207_4253b/task_plan-task4862c61c-4d21-4e5b-874e-617596a8a29f_网段侦查与_ad_资产测绘/tool_calls/1_scan_port_scan_ad_ports_subnet/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261207-130148-pid1538164/aispace/1_session_20261207_4253b/task_plan-task4862c61c-4d21-4e5b-874e-617596a8a29f_网段侦查与_ad_资产测绘/tool_calls/1_scan_port_scan_ad_ports_subnet/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261207-130148-pid1538164/aispace/1_session_20261207_4253b/task_plan-task4862c61c-4d21-4e5b-874e-617596a8a29f_网段侦查与_ad_资产测绘/tool_calls/1_scan_port_scan_ad_ports_subnet/result.txt)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261207-130148-pid1538164/aispace/1_session_20261207_4253b/task_plan-task4862c61c-4d21-4e5b-874e-617596a8a29f_网段侦查与_ad_资产测绘/tool_calls/1_scan_port_scan_ad_ports_subnet/manifest.json)
