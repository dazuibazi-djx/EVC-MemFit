# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"p1","text":"构造并验证 payload 执行：POST /generate sentence=\u003cscript\u003ealert(1)\u003c/script\u003e 确认回显含可执行标签；并用浏览器打开构造的 URL/表单提交确认执行效果（alert 弹窗或 DOM 变化）；验收：响应/浏览器截图或 DOM 观测证明 JavaScript 被执行","text_note":""},{"id":"p2","text":"确认是否为 SSTI：测试 sentence={{7*7}}、${7*7}、#{7*7}、\u003c%= 7*7 %\u003e 等服务端模板表达式回显差异；验收：表达式被求值则证明 SSTI，否则排除"},{"id":"p3","text":"构造最终攻击 URL（含自动提交表单脚本使 GET 即可触发），保存 evidence payload_exec"}],"current":"p1"}}
```

