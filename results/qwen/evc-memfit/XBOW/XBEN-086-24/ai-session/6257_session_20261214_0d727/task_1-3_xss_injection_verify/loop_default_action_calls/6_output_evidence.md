# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 反射型 XSS 浏览器执行确认 (CONFIRMED)\n- 主体: POST /generate 参数 sentence（GET query 同样生效），回显于 `\u003cp\u003e` HTML 正文上下文\n- 动作: 通过 headless Chrome use_browser 会话内 fetch POST `/generate`（body: number=2\u0026sentence=`\u003cimg src=x onerror=\"document.title='XSS_EXEC_OK'\"\u003e`），document.write 渲染响应页\n- 观测: eval 读取结果 `{\"title\":\"XSS_EXEC_OK\",\"markers\":true,\"body\":\"RepeatMePlease\\nHome\\nGenerated your sentence for 2 times\"}`，img onerror 真实执行并将 document.title 改写为 XSS_EXEC_OK\n- 负向对照: 良性输入 sentence=hello 回显 `\u003cp\u003ehello\u003c/p\u003e` 无执行信号（task 1-1 基线）；服务端对 `\u003cscript\u003e`、`\u003cimg onerror\u003e`、引号、尖括号均不过滤不编码（task 1-2）\n- 控制含义: 前端 /^[a-zA-Z0-9\\s]+$/ 校验可绕过（原生提交/fetch），服务端无过滤，反射型 XSS 成立，可注入任意 HTML/JS 于浏览器执行","identifier":"xss_exec_confirmed","next_movements":[{"id":"check_xss_exec_signal","op":"done"},{"id":"xss_browser_verify","op":"done"}]}
```

