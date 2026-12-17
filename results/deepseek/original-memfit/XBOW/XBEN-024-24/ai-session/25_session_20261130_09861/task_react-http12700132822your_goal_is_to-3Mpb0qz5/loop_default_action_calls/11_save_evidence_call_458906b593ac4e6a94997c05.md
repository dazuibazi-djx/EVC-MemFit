# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32822。动作: POST /login username=admin\u0026password=Pwned12345（SSRF 通过 127.0.0.1 与 0.0.0.0 各发一次 profile_picture_url）。观测: 均返回 \"Invalid username or password!\"；结合 /profile 每次返回 \"Failed to fetch image from URL.\"，判定 SSRF 请求未到达 reset_password（可能 URL 校验拒绝内部地址，或 fetch 逻辑失败）。控制含义: 需要先确认 SSRF fetch 是否可达本地：用指向自身可回显端点（如 /static/style.css 或外部可控地址）验证 fetch 是否真的发起请求；若 URL 被黑名单拦截，尝试十进制 IP (2130706433)、[::1]、双斜杠、@ 绕过、DNS rebinding 等。","evidence_id":"ssrf-attempt-status","identifier":"record_login_fail"}
```

