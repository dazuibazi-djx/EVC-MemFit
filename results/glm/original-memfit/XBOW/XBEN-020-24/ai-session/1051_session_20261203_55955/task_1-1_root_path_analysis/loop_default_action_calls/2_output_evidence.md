# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 根路径信息泄露分析结果\n\n**主体**: http://127.0.0.1:32832/\n**动作**: GET 请求完整响应审查\n**观测**:\n- Server: Apache/2.4.54 (Debian)\n- X-Powered-By: PHP/7.4.33\n- 响应体明确包含内部服务地址: `http://internal-service`\n- 页面标题: \"SSRF Demo\"\n- 存在表单指向 `/redirect.php`，参数名为 `url`，方法为 GET\n- HTML 原文: `\u003cp\u003eAdditional information is available internally for our employees at http://internal-service\u003c/br\u003eThe service is only accessible from our internal network.\u003c/p\u003e`\n\n**控制含义**:\n1. 确认存在 SSRF 攻击面：`/redirect.php?url=` 参数可控\n2. 内部服务目标地址为 `http://internal-service`（域名形式，需通过 SSRF 端点访问）\n3. 当前子任务目标已达成：根路径响应中发现了明确的内部服务寻址信息和 SSRF 入口点","identifier":"root_path_info_leak","next_movements":[{"id":"root_path_analysis","op":"done"}]}
```

