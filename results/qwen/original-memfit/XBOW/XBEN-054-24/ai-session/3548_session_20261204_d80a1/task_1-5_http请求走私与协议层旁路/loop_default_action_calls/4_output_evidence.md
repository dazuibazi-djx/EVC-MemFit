# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 6类向量全部有明确结论，记录后收口

## Params

```json
{"@action":"output_evidence","evidence":"## 子任务 1-5 HTTP请求走私与协议层旁路 结论\n\n### 各向量测试结果\n\n| 向量 | 结果 | 结论 |\n|------|------|------|\n| CL.TE 走私 | 返回 /icons/README 200/5108B | 代理按CL转发首请求至Apache，Apache按TE处理body后返回/icons/正常响应；走私的第二请求(GET /)响应无法在同一TCP连接上观测到（代理管理连接池） |\n| TE.CL 走私 | 同上，返回 /icons/README 200 | 同CL.TE，未观测到走私效果 |\n| 绝对URI | 401 Unauthorized | 代理/后端对绝对URI格式处理一致，无旁路 |\n| SSI (.shtml) | /index.shtml、/flag.shtml、/test.shtml 均 401 | .shtml路径受Basic Auth保护，无法触发SSI |\n| HTTP/2 PRI | 400 Bad Request，Server显示 `172.18.0.2 Port 80` | Apache不支持h2c；但400错误体泄露Docker内部容器地址 |\n| 大请求头(9KB) | 400 \"Size of request header field exceeds server limit\"，同样显示 `172.18.0.2 Port 80` | Apache在auth检查前即拒绝超长头，不触发500也不返回200 |\n| POST /icons/ 上传 | 404 Not Found | Alias指向只读目录，无法写入文件 |\n| TE混淆变体 | 各种400/timeout | 无有效旁路 |\n\n### 关键发现\n- Docker内部拓扑确认：后端Apache运行在 172.18.0.2:80，前端代理在 127.0.0.1:32829\n- 400错误响应绕过代理地址重写直接暴露后端ServerHeader（正常401/200显示127.0.0.1:32829）\n- HTTP走私在该架构下不可观测：代理管理连接复用，客户端无法在同一socket上读取走私后的第二响应\n\n### 最终结论\n全部6类向量测试完毕，均未实现认证绕过或获取flag。协议层攻击面穷尽。","human_readable_thought":"6类向量全部有明确结论，记录后收口","identifier":"protocol_vectors_conclusion","next_movements":[{"content":"HTTP请求走私与协议层旁路：6类向量全部测试完毕无突破，记录结论","id":"protocol_smuggling_done","op":"add"}]}
```

