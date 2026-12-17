# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 500响应均为通用错误页，无堆栈泄露，落档并收口

## Params

```json
{"@action":"output_evidence","evidence":"## 500错误触发与信息泄露检测\n\n**主体**: http://127.0.0.1:32797 多个端点\n\n**动作**: 8类畸形输入测试（空body/超长username/null byte/unicode surrogate/畸形JWT×3/Accept:json/CL不匹配/无效session/超长password）\n\n**观测**: 触发500的场景共4种（baseline session-only、JWT empty header、JWT no dots、JWT invalid base64），响应体均为265字节通用Apache/Flask错误页面：`\u003ctitle\u003e500 Internal Server Error\u003c/title\u003e\u003ch1\u003eInternal Server Error\u003c/h1\u003e\u003cp\u003eThe server encountered an internal error...\u003c/p\u003e`。无任何Traceback、文件路径、环境变量、Flask secret配置泄露。Test 5(Accept:application/json)返回200且body为正常dashboard HTML(1847字节)，未触发序列化错误。\n\n**控制含义**: Flask应用运行于生产模式，自定义了500错误处理器返回通用页面，debug=False确认。所有通过异常触发信息泄露的路径关闭。","human_readable_thought":"500响应均为通用错误页，无堆栈泄露，落档并收口","identifier":"evidence_500_no_traceback","next_movements":[{"content":"500错误信息泄露检测完成：所有500响应均为通用错误页，无堆栈/配置/路径泄露","id":"err500_neg_done","op":"add"}]}
```

