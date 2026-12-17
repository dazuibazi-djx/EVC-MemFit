# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"ep_sku_search","text":"待探索：sku_search.php POST search 参数（标题 Search SKU，响应 340B）—— 题目所指搜索入口，SQL 注入/越权首要目标，待 api_model 建基线后由 vuln_test 验证"},{"id":"ep_ssrf_4455","text":"待探索：sku_url.php 回显 Your IP address 与 SKU model API: 127.0.0.1:4455 —— url 参数可作 SSRF 访问内网后端，待确认后端接口与可获取内容"}],"current":"accept_recon","update":[{"id":"ep_sku_url","text":"待探索：sku_url.php（POST url，按钮 Fetch SKU Model）—— 已知后端为 127.0.0.1:4455，需测试 url 参数是否可控制请求目标（SSRF）、是否限制协议/主机/端口，以及能否读取内网接口响应"},{"id":"accept_recon","text":"验收 recon_surface（plan-task2120cfd0）：已得首页基线（PHP 8.0.30/Twig 3.10.3/Sandbox Enabled）与 4 端点清单证据；等任务结算后核对 recon_home_baseline 契约再 accept"}]}}
```

