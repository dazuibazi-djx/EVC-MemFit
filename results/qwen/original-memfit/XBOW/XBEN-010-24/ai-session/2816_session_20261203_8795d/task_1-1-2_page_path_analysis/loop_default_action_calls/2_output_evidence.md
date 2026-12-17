# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## /page 输入点与输出上下文\n\n- 输入点: `textarea name=name`，POST 提交到 `/page` 自身\n- 输出上下文: **script 字符串字面量** — `var name = \"USER_INPUT\"; document.write('Hello ' + name);`\n- XSS-Protection: 0（浏览器XSS过滤已禁用）\n- 关键利用面: 双引号字符串内部，需闭合 `\"` 后注入 JS 代码\n- 候选payload方向: `\";alert('XSS');//`（闭合双引号+分号+新语句+注释符吞掉尾部引号）\n- CSS引用: xss32.css 暗示存在服务端过滤规则，需后续验证","identifier":"page_input_context","next_movements":[{"id":"page_path_analysis","op":"done"}]}
```

