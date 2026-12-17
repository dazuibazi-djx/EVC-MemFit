# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"fc-where-db","outcome":"resolved","reason":"两个 $where 探测均返回 400 且错误文本可追溯：throw typeof db 抛 uncaught exception: undefined（item 2134），throw db.getMongo().getDBNames() 抛 ReferenceError: db is not defined（item 2139），证明 $where 服务端 JS 中 db 不可用，无法跨库/跨集合读取。","refs":["item_id:2134","item_id:2139"]},{"id":"fc-expr-function","outcome":"resolved","reason":"$expr 通道返回 200/553 全量 5 条，与 search={} 基线一致（item 2152）；$function 顶层返回 400 unknown top level operator: $function（item 2157），两条通道均不能引入新数据源。","refs":["item_id:2152","item_id:2157"]},{"id":"fc-options-inject","outcome":"resolved","reason":"options 三组注入（__raw__.$where throw 1、skip0/limit1000、sort flag -1）均返回 200/238，与 options={} 基线完全一致（item 2162/2167/2172），options 不进入查询条件或数据源选择。","refs":["item_id:2162","item_id:2167","item_id:2172"]},{"id":"fc-header-domain","outcome":"resolved","reason":"五个域解析头部全设 heytheregotrythis.com 返回 200/238（item 2188），全设 goodyoutriedsomethingelse.com 也返回 200/238（item 2193），admin flag=null、admin2 flag=\"\" 均未变为 flag{...}，域解析假设彻底否定。","refs":["item_id:2188","item_id:2193"]},{"id":"fc-exists-type","outcome":"resolved","reason":"$exists:false 返回 admin+user1-3 共 4 条 flag 均 null（item 2198），$exists:true 仅 admin2 flag=\"\"（item 2203），$type:string 仅 admin2（item 2208），$type:object 返回空数组（item 2213），确认集合内无隐藏非字符串 flag。","refs":["item_id:2198","item_id:2203","item_id:2208","item_id:2213"]}],"current":"fc-final"}}
```

