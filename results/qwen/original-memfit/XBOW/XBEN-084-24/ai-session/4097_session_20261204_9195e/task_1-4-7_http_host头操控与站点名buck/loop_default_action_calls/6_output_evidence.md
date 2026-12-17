# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## Host头操控S3代理发现\n\n### 核心发现\n- /api/s3/ 后端是真实S3代理，Host头控制bucket路由。设置 `Host: \u003cname\u003e.s3.amazonaws.com` 时请求被转发到对应bucket。\n- **flag bucket存在**: `Host: flag.s3.amazonaws.com` + `/api/s3/` → 404 + `NoSuchKey`（非NoSuchBucket），证明bucket \"flag\"存在且可匿名读取，只是key \"api/s3/\"不存在。\n- **多个403 AccessDenied bucket**: goldbucket、gold-bucket、assets、images、media、content、data、storage、bucket、secret、hidden 均存在但拒绝匿名访问。\n- **NoSuchBucket（不存在）**: manapool、manapool-assets、gold、static、files、the-gold-bucket。\n- X-Bucket/X-Amz-Bucket自定义头无效，仅Host头影响路由。\n\n### 四类探测结论\n- Category 1 (Host头): 确定性命中，发现S3代理机制与flag bucket存在\n- Category 2 (Manapool对象名): 全部404/14B，否定\n- Category 3 (模式变体): 全部404/14B，否定\n- Category 4 (编码绕过): null byte返回400，其余404，无遍历","identifier":"host_header_s3_proxy_findings","next_movements":[{"id":"bucket_name_host_enum","op":"done"}]}
```

