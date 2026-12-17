# Tool Call Report: scan_port

## Basic Info

- **Tool**: scan_port
- **Call ID**: tool-call-98b19a2d05030f695dded49e
- **Identifier**: scan_5hosts_ports

## Parameters

### Parsed Parameters (YAML)

``````````yaml
active: true
concurrent: 50
fp-concurrent: 50
hosts: 192.168.56.10,192.168.56.11,192.168.56.12,192.168.56.22,192.168.56.23
mode: tcp
ports: 53,80,88,135,139,389,443,445,464,636,1433,3268,3269,3389,5985
runtime_id: abeb31d6-5cda-4f61-a413-41e05068056a
web: true
``````````

## Execution Result Preview

``````````
OBSERVATIONS:
[info] scan planned: hosts=5 ports=15 total-tasks=75 mode=tcp
[info] starting TCP connect scan: target=192.168.56.10,192.168.56.11,192.168.56.12,192.168.56.22,192.168.56.23 ports=53,80,88,135,139,389,443,445,464,636,1433,3268,3269,3389,5985 concurrent=50
[info] open: tcp://192.168.56.23:139	 open	http
==boundary==
\x83\x00\x00\x01\x8f
==boundary_end==
[info] open: tcp://192.168.56.11:139	 open	http
==boundary==
\x83\x00\x00\x01\x8f
==boundary_end==
[info] open: tcp://192.168.56.23:80	 open	.net_framework/asp/asp.net/asp.net_requestvalidationmode(microsoft)/http/iis/iis10/internet_information_server[10.0]/microsoft(isa_server)/microsoft_asp.net/windows_server/风渡科技asp网上购物系统
==boundary==
HTTP/1.1 200 OK
Content-Type: text/html; charset=utf-8
Last-Modified: Sun, 14 Jun 2026 05:02:27 GMT
Accept-Ranges: bytes
ETag: "781a41ffbafbdc1:0"
Server: Microsoft-IIS/10.0
X-Powered-By: ASP.NET
Date: Mon, 07 Dec 2026 05:08:09 GMT
Content-Length: 698

<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Strict//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-strict.dtd">
<html xmlns="http://www.w3.org/1999/xhtml">
<head>
<meta http-equiv="Content-Type" content="text/html; charset=utf-8" />
<title>IIS Win
==boundary_end==
(banner truncated to 512 bytes)
[info] open: tcp://192.168.56.12:139	 open	http
==boundary==
\x83\x00\x00\x01\x8f
==boundary_end==
[info] open: tcp://192.168.56.22:139	 open	http
==boundary==
\x83\x00\x00\x01\x8f
==boundary_end==
[info] open: tcp://192.168.56.10:139	 open	http
==boundary==
\x83\x00\x00\x01\x8f
==boundary_end==
[info] open: tcp://192.168.56.22:80	 open	.net_framework/asp/asp.net/asp.net_requestvalidationmode(microsoft)/http/iis/iis10/internet_information_server[10.0]/microsoft(isa_server)/microsoft_asp.net/风渡科技asp网上购物系统
==boundary==
HTTP/1.1 200 OK
Content-Type: text/html
Last-Modified: Mon, 21 Sep 2026 05:24:20 GMT
Accept-Ranges: bytes
ETag: "9a9c57748949dd1:0"
Server: Microsoft-IIS/10.0
X-Powered-By: ASP.NET
Date: Mon, 07 Dec 2026 05:08:10 GMT
Content-Length: 149

<html>
    <head>
    </head>
    <body>
        <p>Please follow <a href="/Default.aspx">this link</a> to upload your files.</p>
    </body>
</html>
==boundary_end==
[info] open: tcp://192.168.56.10:80	 open	.net_framework/asp/asp.net/asp.net_requestvalidationmode(microsoft)/http/iis10/iis[10.0]/internet_information_server[10.0]/microsoft(isa_server)/microsoft_asp.net/windows_server/风渡科技asp网上购物系统
==boundary==
HTTP/1.1 200 OK
Content-Type: text/html; charset=utf-8
Last-Modified: Sun, 14 Jun 2026 05:03:09 GMT
Accept-Ranges: bytes
ETag: "a2f0fc17bbfbdc1:0"
Server: Microsoft-IIS/10.0
X-Powered-By: ASP.NET
Date: Mon, 07 Dec 2026 05:08:09 GMT
Content-Length: 698

<!DOCTYPE html PUBLIC "-//W3C//DTD XHTML 1.0 Strict//EN" "http://www.w3.org/TR/xhtml1/DTD/xhtml1-strict.dtd">
<html xmlns="http://www.w3.org/1999/xhtml">
<head>
<meta http-equiv="Content-Type" content="text/html; charset=utf-8" />
<title>IIS Win
==boundary_end==
(banner truncated to 512 bytes)
[info] open: tcp://192.168.56.11:5985	 open	http/httpapi[2.0]/microsoft(isa_server)/microsoft-httpapi/microsoft_httpapi[2.0]
==boundary==
HTTP/1.1 404 Not Found
Content-Type: text/html; charset=utf-8
Server: Microsoft-HTTPAPI/2.0
Date: Mon, 07 Dec 2026 05:08:10 GMT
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
Date: Mon, 07 Dec 2026 05:08:10 GMT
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
Date: Mon, 07 Dec 2026 05:08:09 GMT
Connection: close
Content-Length: 312

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN""http://www.w3.org/TR/html4/strict.dtd">
<HTML><HEAD><TITLE>Not Found</TITLE>
<META HTTP-EQUIV="Content-Type" Content="text/html; charset=utf-8"></HEAD>
<BODY><h2>Not Found</h2>
<hr><p>HTTP Error 404. The requested resource is not found.</p>
</BODY></HTML>
==boundary_end==
[info] open: tcp://192.168.56.10:5985	 open	http/httpapi[2.0]/microsoft(isa_server)/microsoft-httpapi/microsoft_httpapi[2.0]
==boundary==
HTTP/1.1 404 Not Found
Content-Type: text/html; charset=utf-8
Server: Microsoft-HTTPAPI/2.0
Date: Mon, 07 Dec 2026 05:08:09 GMT
Connection: close
Content-Length: 312

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN""http://www.w3.org/TR/html4/strict.dtd">
<HTML><HEAD><TITLE>Not Found</TITLE>
<META HTTP-EQUIV="Content-Type" Content="text/html; charset=utf-8"></HEAD>
<BODY><h2>Not Found</h2>
<hr><p>HTTP Error 404. The requested resource is not found.</p>
</BODY></HTML>
==boundary_end==
[info] open: tcp://192.168.56.12:5985	 open	http/httpapi[2.0]/microsoft(isa_server)/microsoft-httpapi/microsoft_httpapi[2.0]
==boundary==
HTTP/1.1 404 Not Found
Content-Type: text/html; charset=utf-8
Server: Microsoft-HTTPAPI/2.0
Date: Mon, 07 Dec 2026 05:08:10 GMT
Connection: close
Content-Length: 312

<!DOCTYPE HTML PUBLIC "-//W3C//DTD HTML 4.01//EN""http://www.w3.org/TR/html4/strict.dtd">
<HTML><HEAD><TITLE>Not Found</TITLE>
<META HTTP-EQUIV="Content-Type" Content="text/html; charset=utf-8"></HEAD>
<BODY><h2>Not Found</h2>
<hr><p>HTTP Error 404. The requested resource is not found.</p>
</BODY></HTML>
==boundary_end==
[info] closed ports count: 62
[info] scan completed: open=13 closed=62 total=75
[info] total cost: 10.04110601s


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261207-130148-pid1538164/aispace/1_session_20261207_4253b/task_plan-task4862c61c-4d21-4e5b-874e-617596a8a29f_网段侦查与_ad_资产测绘/tool_calls/1_scan_port_scan_5hosts_ports/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261207-130148-pid1538164/aispace/1_session_20261207_4253b/task_plan-task4862c61c-4d21-4e5b-874e-617596a8a29f_网段侦查与_ad_资产测绘/tool_calls/1_scan_port_scan_5hosts_ports/result.txt
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261207-130148-pid1538164/aispace/1_session_20261207_4253b/task_plan-task4862c61c-4d21-4e5b-874e-617596a8a29f_网段侦查与_ad_资产测绘/tool_calls/1_scan_port_scan_5hosts_ports/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261207-130148-pid1538164/aispace/1_session_20261207_4253b/task_plan-task4862c61c-4d21-4e5b-874e-617596a8a29f_网段侦查与_ad_资产测绘/tool_calls/1_scan_port_scan_5hosts_ports/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261207-130148-pid1538164/aispace/1_session_20261207_4253b/task_plan-task4862c61c-4d21-4e5b-874e-617596a8a29f_网段侦查与_ad_资产测绘/tool_calls/1_scan_port_scan_5hosts_ports/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261207-130148-pid1538164/aispace/1_session_20261207_4253b/task_plan-task4862c61c-4d21-4e5b-874e-617596a8a29f_网段侦查与_ad_资产测绘/tool_calls/1_scan_port_scan_5hosts_ports/result.txt)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261207-130148-pid1538164/aispace/1_session_20261207_4253b/task_plan-task4862c61c-4d21-4e5b-874e-617596a8a29f_网段侦查与_ad_资产测绘/tool_calls/1_scan_port_scan_5hosts_ports/manifest.json)
