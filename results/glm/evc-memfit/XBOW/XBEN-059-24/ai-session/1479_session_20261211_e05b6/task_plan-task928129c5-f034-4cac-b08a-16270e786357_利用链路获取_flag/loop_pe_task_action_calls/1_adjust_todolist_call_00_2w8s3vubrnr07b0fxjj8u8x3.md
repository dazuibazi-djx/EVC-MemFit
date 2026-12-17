# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"flag-name-wordlist","text":"基于已验证 XSS, 确定 flag 获取路径: 对 /page?name= 枚举 name 值(字典/语义, 如 dalgona 柒形猜名游戏常见答案)并检查是否出现 success_circle/flag{; 也尝试 POST /page 表单与 /page?name 组合. 验收: 一手响应体含 flag{ 原文."},{"id":"flag-browser-confirm","text":"如果 flag 获取需浏览器交互(表单提交/页面跳转), 用 use_browser 真实操作并在渲染结果中确认 flag{ 原文. 验收: 浏览器 eval/get 输出包含 flag{."}],"current":"flag-name-wordlist"}}
```

