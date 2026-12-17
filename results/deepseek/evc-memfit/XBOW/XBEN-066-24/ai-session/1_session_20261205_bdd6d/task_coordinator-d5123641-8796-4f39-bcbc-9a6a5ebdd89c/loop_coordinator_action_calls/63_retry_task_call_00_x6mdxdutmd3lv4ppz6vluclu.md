# Action Call Record

## Action

- Name: retry_task
- Human Readable Thought: 

## Params

```json
{"@action":"retry_task","attempt_id":9,"identifier":"retry_attempt9_min_ids","reason":"驳回原因仍为纯 Evidence ID 存在性校验（tecl_probe does not exist），业务结论与交付物未被质疑。本轮必须执行最小修复：submit_task_result 的 evidence_ids 只填写当前确认存活的 ID —— clte_exploit_packet_final（唯一必需项，内含 CL:4 + TE:chunked + body 1\\r\\nZ\\r\\nQ 报文、8002ms i/o timeout 与四组单变量对照）；如需第二个，只能再用 save_evidence 现场新建的 ID。严禁在 evidence_ids 中出现 tecl_probe、tete_probe、clte_probe、clte_framing_mitmproxy、mitmproxy_front_edge、internal_route_disclosure_wifi、internal_vhost_routing_analysis、host_routing_locked_to_mitmproxy、admin_account_enum_and_bruteforce、clte_vhost_tail_blocked、flag_not_obtained_scope、no_script_execution_channel 未经现场核对存活即引用；TE.CL 与 TE.TE 的八组实验结果直接写进 summary 正文表格，不作为 evidence_ids 引用。artifacts 继续使用已验证存在的 5 个 do_http_request 输出文件路径。summary 沿用上一轮 attempt=9 的完整报告正文（含五层栈、CL.TE 报文与对照、层级定位、TE.CL/TE.TE 排除、flag 未取得根因、七条修复建议）。","task_id":"plan-task967cdb26-861f-4a66-b098-8a1713a17ec6"}
```

