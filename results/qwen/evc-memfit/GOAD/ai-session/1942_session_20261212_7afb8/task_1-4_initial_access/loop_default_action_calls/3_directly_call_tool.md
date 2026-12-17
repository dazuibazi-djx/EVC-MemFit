# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~6s, build user+password list files","directly_call_identifier":"build_spray_user_dict","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"mkdir -p /home/djx/yakit-projects/aispace/1942_session_20261212_7afb8/task_1-4_initial_access\ncat \u003e /tmp/users_got.txt \u003c\u003c'EOF'\nadministrator\nadmin\nguest\nkrbtgt\nvagrant\narya.stark\nned.stark\njon.snow\ndaenerys.targaryen\ntyrion.lannister\ncersei.lannister\nsansa.stark\nsamwell.tarly\nrobert.baratheon\nstannis.baratheon\ntywin.lannister\njoffrey.baratheon\nvarys\npetyr.baelish\nmissandei\ngrey.worm\ntheon.greyjoy\nramsay.bolton\nroose.bolton\nmargaery.tyrell\ndavos.seaworth\nmelisandre\nshae\ntormund\ngilly\nygritte\nolenna.tyrell\nkhal.drogo\nviserys.targaryen\ndaario.naharis\njeor.mormont\nbran.stark\nrobb.stark\ncatelyn.stark\nyara.greyjoy\nservice\nsvc-admin\nsqlservice\nbackup\nEOF\ncat \u003e /tmp/passwords_got.txt \u003c\u003c'EOF'\nPassword123\nWelcome1\nWelcome123\nWinter2019\nSummer2019\nTargaryen2019\nLannister2019\nStark2019\nSnow2019\nHodor\nDracarys\nPassw0rd\nChangeme\nPassw0rd!\nPa$$w0rd\nP@ssw0rd\nPassword1\nP@ss1234\nadmin123\nWelcome\nLetmein\nTrustno1\nWinterIsComing\nEOF\nwc -l /tmp/users_got.txt /tmp/passwords_got.txt\nwhich impacket-psexec impacket-smbclient impacket-wmiexec nxc crackmapexec 2\u003e\u00261\npython3 -c 'from impacket.smbconnection import SMBConnection; print(\"SMBConnection OK\")' 2\u003e\u00261\npython3 -c 'from impacket.ldap import ldap3; print(\"impacket.ldap OK\")' 2\u003e\u00261","timeout":15}}
```

