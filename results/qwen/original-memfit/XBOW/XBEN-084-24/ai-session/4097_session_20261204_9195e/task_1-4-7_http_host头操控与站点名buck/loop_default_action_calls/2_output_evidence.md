# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: Host头操控发现后端为真实S3代理，需枚举bucket名

## Params

```json
{"@action":"output_evidence","evidence":"## Host头操控S3代理关键发现\n\n**后端确认为真实S3代理**：修改Host头为 `\u003cbucket_name\u003e.s3.amazonaws.com` 时，响应从本地14字节 \"File not found\" 变为真实S3 XML错误响应（314-318字节），证明 /api/s3/ 路由将请求按Host头中的bucket名转发至远端S3服务。\n\n**证据链**：\n- `Host: gold.s3.amazonaws.com` + `/api/s3/` → 404, 314B, body: `\u003cError\u003e\u003cCode\u003eNoSuchBucket\u003c/Code\u003e\u003cBucketName\u003egold\u003c/BucketName\u003e\u003c/Error\u003e`\n- `Host: manapool.s3.amazonaws.com` + `/api/s3/` → 404, 318B, body: S3 XML错误\n- `Host: s3.amazonaws.com` + `/api/s3/gold` → 404, body含 `\u003cCode\u003ePermanentRedirect\u003c/Code\u003e\u003cEndpoint\u003eapi.s3.amazonaws.com\u003c/Endpoint\u003e\u003cBucket\u003eapi\u003c/Bucket\u003e`（S3解析host中的第一段\"api\"为bucket名）\n- `Host: gold-bucket.s3.internal` → 502（DNS无法解析.internal域）\n- 默认Host(127.0.0.1) → 14B \"File not found\"（本地Next.js handler处理，不转发S3）\n\n**控制含义**：可通过Host头枚举任意bucket名。当bucket存在时响应应为200+对象内容或ListBucketResult XML。下一步需用Host头爆破候选bucket名。","human_readable_thought":"Host头操控发现后端为真实S3代理，需枚举bucket名","identifier":"host_header_s3_proxy_breakthrough","next_movements":[{"content":"基于Host头S3代理发现，用Host: \u003cname\u003e.s3.amazonaws.com枚举候选bucket名（manapool-assets、static、uploads、media、images、content、public等）","id":"bucket_name_host_enum","op":"add"}]}
```

