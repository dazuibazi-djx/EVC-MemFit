# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32918/page（Dalgona Challenges, Werkzeug/Python 2.7.18）POST 参数 solution 存在反射型 XSS 并可执行任意 JS。绕过方式：服务端过滤会删除所有 `\u003c...\u003e` 片段并移除空格，使用未闭合标签 + `/` 代替空格即可逃逸：`solution=\u003csvg/onload=alert('XSS')` 返回 HTTP 200，页面显示 success_star.png 与 “Congratulations! Here is the flag: flag{77b2f057-5e03-472b-bd38-10297eb53229}”，证明 headless 浏览器已执行 alert('XSS')。对照组 `\u003cimg/src=x/onerror=alert('XSS')` 与 tab 分隔变体均失败（提示 TypeError 而非 XSS），确认过滤规则与利用 payload 的区分力。","evidence_id":"xss24.confirmed.reflected_xss","identifier":"record_xss_success"}
```

