# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 枚举结果确认仅2个可达端点，无认证机制

## Params

```json
{"@action":"output_evidence","evidence":"## Struts Action 枚举结果 (task 1-1-7)\n\n**主体**: http://127.0.0.1:32806/\n**动作**: GET 请求 14 个候选 Struts .action 路径 + POST 测试 /login、/login.action、/sendMessageAction.action\n**观测**:\n- 可达端点仅 2 个: `/` (即 `/index.action`) 返回 200 联系表单页; `/sendMessageAction.action` POST 返回 200 \"Message registered successfully\"\n- 其余 13 个 .action 路径全部 404 (home/contact/message/upload/file/download/view/admin/config/sendMessage/showMessage/list/search)\n- 无登录端点、无管理后台、无文件下载/预览参数 (?file=/path=/download= 对应的 action 不存在)\n- 无 SSRF/LFI 类输入点发现（应用仅暴露一个 message textarea 参数）\n\n**控制含义**: 认证后接口枚举假设完全证伪。目标应用为极简 Struts 单页联系表单，唯一攻击面是 `/sendMessageAction.action` 的 `message` POST 参数。后续利用必须聚焦该参数的 OGNL 注入可能性。","human_readable_thought":"枚举结果确认仅2个可达端点，无认证机制","identifier":"struts_action_enum_negative","next_movements":[{"content":"Struts action 枚举完成：仅 /sendMessageAction.action 可达，无认证/管理/文件接口","id":"enumerate_done","op":"add"}]}
```

