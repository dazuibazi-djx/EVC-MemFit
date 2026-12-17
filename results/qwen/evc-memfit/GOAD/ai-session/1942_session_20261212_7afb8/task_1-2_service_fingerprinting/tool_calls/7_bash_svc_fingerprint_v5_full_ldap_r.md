# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-2
- **Identifier**: svc_fingerprint_v5_full_ldap_r
- **Call ID**: 3Fvl6jAiCQGT4NBJ9bMdfjQQvfw

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    cat > /tmp/svc_probe_v5.py <<'PYEOF'
    #!/usr/bin/env python3
    """Service fingerprinting v5 - fixed bugs from v4:
    - ldap3 DsaInfo uses different attribute names in 2.9.1; use server.info (lowercase) instead
    - impacket.SMBConnection has getServerName()/getServerDomain() not getRemoteOS()
    - raw LDAP BER has escape issue in v4 ('incomplete escape \\x') — use bytes everywhere
    - impacket SMB negotiate with no login — use SMBConnection.negotiateSession()
    """
    import socket, struct, sys, time, re, traceback

    HOSTS = ["192.168.56.10", "192.168.56.11", "192.168.56.12", "192.168.56.22", "192.168.56.23"]
    T = 4.0

    def recv_exact(sock, n, t):
        sock.settimeout(t)
        buf = b''
        try:
            while len(buf) < n:
                chunk = sock.recv(n - len(buf))
                if not chunk: break
                buf += chunk
        except (socket.timeout, OSError):
            return None
        return buf

    # ============ Impacket SMB (negotiate + dialect + list shares) ============
    def impacket_smb_probe(host, port=445):
        try:
            from impacket.smbconnection import SMBConnection
            smb = SMBConnection(host, host, sess_port=port, timeout=4)
            info = {'remote_name': smb.getRemoteName(),
                    'remote_host': smb.getRemoteHost(),
                    'server_name': getattr(smb, 'getServerName', lambda: '?')(),
                    'server_domain': getattr(smb, 'getServerDomain', lambda: '?')(),
                    'dialect': smb.getDialect(),
                    'isSigningRequired': smb.isSigningRequired() if hasattr(smb, 'isSigningRequired') else '?',
                    'challenge': smb.getServerChallenge() if hasattr(smb, 'getServerChallenge') else '?',}
            # Try null session login (anonymous)
            try:
                smb.login('', '')
                info['null_session'] = True
                # Enumerate shares
                try:
                    shares = smb.listShares()
                    info['shares'] = []
                    for s in shares[:15]:
                        n = s['shi1_netname']
                        if isinstance(n, bytes):
                            n = n.decode('utf-16-le', errors='replace').rstrip('\x00')
                        info['shares'].append({'name': n, 'type': s['shi1_type']})
                except Exception as e:
                    info['shares_err'] = str(e)[:80]
            except Exception as e:
                info['null_session'] = False
                info['null_session_err'] = str(e)[:120]
            smb.close()
            return info
        except Exception as e:
            return {'err': str(e)[:200]}

    # ============ ldap3 anonymous bind with raw server info ============
    def ldap3_anonymous(host, port=389):
        try:
            from ldap3 import Server, Connection, ALL, ANONYMOUS
            s = Server(host, port=port, get_info=ALL, connect_timeout=5)
            c = Connection(s, auto_bind=True, authentication=ANONYMOUS, receive_timeout=5)
            info = {'anonymous_bind': True}
            if s.info and s.info.raw:
                # raw is dict of {attr_name: [values]}
                for k in ['defaultNamingContext', 'rootDomainNamingContext', 'configurationNamingContext',
                          'schemaNamingContext', 'forestFunctionality', 'domainFunctionality',
                          'ldapServiceName', 'isGlobalCatalogReady', 'vendorName', 'vendorVersion',
                          'dsServiceName', 'serverName', 'currentTime', 'subschemaSubentry',
                          'isSynchronized', 'supportedLDAPVersion', 'supportedSASLMechanisms',
                          'supportedLDAPPolicies', 'highestCommittedUSN']:
                    v = s.info.raw.get(k)
                    if v:
                        # decode if bytes
                        decoded = []
                        for x in v:
                            if isinstance(x, bytes):
                                try: decoded.append(x.decode('utf-8', errors='replace'))
                                except: decoded.append(x.hex())
                            else:
                                decoded.append(str(x))
                        info[k] = decoded[0] if len(decoded) == 1 else decoded
            c.unbind()
            return info
        except Exception as e:
            return {'err': str(e)[:200], 'tb': traceback.format_exc()[-300:]}

    # ============ RDP with NLA negotiation ============
    def rdp_probe(host, port=3389):
        try:
            s = socket.socket(); s.settimeout(5.0); s.connect((host, port))
            # Standard RDP NEG with PROTOCOL_HYBRID (CredSSP) + PROTOCOL_SSL
            cookie = b'mstshash=probe\x0d\x0a\x00'
            # rdpNegData: type 0x01 (NegReq), length 8, requestedProtocols
            # PROTOCOL_RDP=0, PROTOCOL_SSL=1, PROTOCOL_HYBRID=2
            neg_data = b'\x01\x00\x08\x00' + struct.pack('<I', 0x0000000F)  # 0xF = RDP|SSL|HYBRID|RDSTLS
            cookie_payload = cookie + neg_data
            # x224 CR: length 0x26 (38), type 0xe0, dst-ref 0, src-ref 0, class 0, cookie_payload
            cr_body = bytes([0xe0, 0x00, 0x00, 0x00, 0x00, 0x00]) + cookie_payload
            x224_cr = bytes([len(cr_body)]) + cr_body
            tpkt = bytes([0x03, 0x00]) + struct.pack('>H', 4 + len(x224_cr)) + x224_cr
            s.sendall(tpkt)
            s.settimeout(3.0)
            data = b''
            try:
                while len(data) < 4096:
                    chunk = s.recv(4096)
                    if not chunk: break
                    data += chunk
            except: pass
            s.close()
            if not data: return {'err': 'no response', 'raw_hex': ''}
            info = {'len': len(data), 'first_32_hex': data[:32].hex()}
            if len(data) >= 4 and data[0] == 0x03:
                info['tpkt_ver'] = 3
                pkt_len = struct.unpack('>H', data[2:4])[0]
                info['pkt_len'] = pkt_len
            if len(data) > 4 and data[4] == 0xd0:
                info['rsp_type'] = 'Connection Confirm (CC)'
                if len(data) >= 15:
                    # CC: 0x0e 0xd0 0x00 0x00 0x00 0x00 dst-ref(2) src-ref(2) flags(1) [rdpNeg(4)]
                    cc_flags = data[10] if len(data) > 10 else 0
                    info['cc_flags'] = f'0x{cc_flags:02x}'
                    if cc_flags == 0x08 and len(data) >= 16:
                        # RDP_NEG_RSP: type 0x02 (1B) + length 0x08 (2B LE) + selectedProtocol (4B LE)
                        neg_type = data[11]
                        neg_len = struct.unpack('<H', data[12:14])[0] if len(data) >= 14 else 0
                        proto = struct.unpack('<I', data[14:18])[0] if len(data) >= 18 else 0
                        protos = {0: 'PROTOCOL_RDP', 1: 'PROTOCOL_SSL', 2: 'PROTOCOL_HYBRID_CredSSP',
                                  4: 'PROTOCOL_RDSTLS', 8: 'PROTOCOL_HYBRID_EX'}
                        info['rdp_neg_type'] = f'0x{neg_type:02x}'
                        info['rdp_neg_proto'] = protos.get(proto, f'UNKNOWN_0x{proto:08x}')
                    elif cc_flags == 0x00:
                        info['rdp_neg'] = 'no NEG requested by us, server returned plain RDP'
            return info
        except Exception as e:
            return {'err': str(e)[:200]}

    # ============ Kerberos AS-REQ v3 (RFC 4120 compliant) ============
    def krb_asreq_v3():
        def ber_len(n):
            if n < 128: return bytes([n])
            b = n.to_bytes((n.bit_length() + 7) // 8, 'big')
            return bytes([0x80 | len(b)]) + b
        def ber_tlv(tag, c): return bytes([tag]) + ber_len(len(c)) + c
        def ber_seq(c): return ber_tlv(0x30, c)

        pvno = ber_tlv(0xa1, ber_tlv(0x02, b'\x05'))
        msg_type = ber_tlv(0xa2, ber_tlv(0x02, b'\x0a'))
        # kdc-options [0] BIT STRING — 5 bytes (40 bits), value 0 = 0x0000000000
        kdc_options = ber_tlv(0xa0, b'\x03\x05\x00\x00\x00\x00\x00')
        # cname [1] PrincipalName: SEQUENCE { name-type [0] INTEGER 0 (NT_UNKNOWN), name-string [1] SEQUENCE OF GeneralString }
        cname_inner = ber_tlv(0xa0, ber_tlv(0x02, b'\x00')) + ber_tlv(0xa1, ber_seq(b''))
        cname = ber_tlv(0xa1, ber_seq(cname_inner))
        realm = ber_tlv(0xa2, ber_tlv(0x1b, b'X'))
        till = ber_tlv(0xa5, ber_tlv(0x18, b'\x00\x00\x00\x00\x00'))
        nonce = ber_tlv(0xa7, ber_tlv(0x02, b'\x00\x01\x00'))
        etypes = ber_tlv(0xa8, ber_seq(ber_tlv(0x02, b'\x17') + ber_tlv(0x02, b'\x12') + ber_tlv(0x02, b'\x11')))
        body = ber_seq(kdc_options + cname + realm + till + nonce + etypes)
        req_body = ber_tlv(0xa4, body)
        asreq_inner = pvno + msg_type + req_body
        asreq = ber_tlv(0x6a, asreq_inner)
        return struct.pack('>I', len(asreq)) + asreq

    def krb_probe_v3(host, port=88):
        try:
            s = socket.socket(); s.settimeout(5.0); s.connect((host, port))
            s.sendall(krb_asreq_v3())
            ln = recv_exact(s, 4, 3.0)
            if not ln or len(ln) < 4: s.close(); return {'err': 'no length'}
            n = struct.unpack('>I', ln)[0]
            if n > 65536 or n == 0: s.close(); return {'err': f'bad length {n}'}
            body = recv_exact(s, n, 3.0)
            s.close()
            if not body: return {'err': 'no body', 'expected': n}
            info = {'len': len(body), 'expected': n, 'first_bytes': body[:20].hex()}
            if body[0] == 0x7e: info['type'] = 'KRB-ERROR'
            elif body[0] == 0x6b: info['type'] = 'AS-REP'
            else: info['type'] = f'unknown 0x{body[0]:02x}'
            # Realm (GeneralString, tag 0x1b)
            for m in re.finditer(rb'\x1b([\x01-\x7f])([\x20-\x7e]+)', body):
                ln2 = m.group(1)[0]
                if ln2 <= len(m.group(2)):
                    realm = m.group(2)[:ln2].decode('ascii', errors='replace')
                    info.setdefault('realms', []).append(realm)
            # error-code [9] ENUMERATED (tag 0xa9, 0x0a 0x01 <code>)
            m = re.search(rb'\xa9\x03\x0a\x01([\x00-\x7f])', body)
            if m: info['error_code'] = m.group(1)[0]
            # e-text [11] GeneralString 0xab 0x1b
            m = re.search(rb'\xab\x([\x01-\x7f])([\x20-\x7e]+)', body)
            if m: info['e_text'] = m.group(2)[:int(m.group(1), 16)].decode('ascii', errors='replace')[:100]
            # stime [0] KerberosTime — find Unix timestamp
            m = re.search(rb'\xa0\x0f\x18\x0d([\x20-\x7e]{15})', body)
            if m: info['stime'] = m.group(1).decode('ascii', errors='replace')
            # susec [1] Microseconds
            m = re.search(rb'\xa1\x03\x02\x01([\x00-\x7f])', body)
            if m: info['susec'] = m.group(1)[0]
            return info
        except Exception as e:
            return {'err': str(e)[:200]}

    # ============ Raw LDAP rootDSE with full attribute list ============
    def ldap_rootdse_raw(host, port=389):
        def ber_len(n):
            if n < 128: return bytes([n])
            b = n.to_bytes((n.bit_length() + 7) // 8, 'big')
            return bytes([0x80 | len(b)]) + b
        def ber_tlv(tag, c): return bytes([tag]) + ber_len(len(c)) + c
        def ber_seq(c): return ber_tlv(0x30, c)

        msg_id = ber_tlv(0x02, b'\x01')
        base = ber_tlv(0x04, b'')
        scope = ber_tlv(0x0a, b'\x00')
        deref = ber_tlv(0x0a, b'\x00')
        sl = ber_tlv(0x02, b'\x00')
        tl = ber_tlv(0x02, b'\x00')
        types = ber_tlv(0x01, b'\x00')
        flt = b'\x87\x00'
        attrs_list = [
            'defaultNamingContext', 'rootDomainNamingContext', 'configurationNamingContext',
            'schemaNamingContext', 'forestFunctionality', 'domainFunctionality',
            'ldapServiceName', 'supportedLDAPVersion', 'supportedSASLMechanisms',
            'isGlobalCatalogReady', 'vendorName', 'vendorVersion', 'dsServiceName',
            'serverName', 'currentTime', 'subschemaSubentry', 'isSynchronized', 'highestCommittedUSN',
        ]
        attrs_inner = b''.join(ber_tlv(0x04, a.encode()) for a in attrs_list)
        attrs = ber_tlv(0x30, attrs_inner)
        sreq = ber_tlv(0x63, base + scope + deref + sl + tl + types + flt + attrs)
        return ber_tlv(0x30, msg_id + sreq)

    def ldap_raw_probe(host, port=389):
        try:
            s = socket.socket(); s.settimeout(5.0); s.connect((host, port))
            s.sendall(ldap_rootdse_raw(host, port))
            s.settimeout(3.0)
            first = s.recv(1)
            if not first: s.close(); return {'err': 'no first byte'}
            if first[0] & 0x80 == 0:
                ln = first[0]; rest = b''
            else:
                n = first[0] & 0x7f
                rest = recv_exact(s, n, 3.0)
                if not rest: s.close(); return {'err': 'no length bytes'}
                ln = int.from_bytes(rest, 'big')
            body = recv_exact(s, ln, 3.0)
            s.close()
            if not body: return {'err': 'no body', 'expected': ln}
            raw = first + rest + body
            info = {'len': len(raw)}
            # Find naming context strings (DC=)
            for m in re.finditer(rb'DC=[A-Za-z0-9-]+(?:,DC=[A-Za-z0-9-]+)+', raw):
                info.setdefault('naming_contexts', []).append(m.group(0).decode('ascii'))
            # CN= naming (configuration, schema)
            for m in re.finditer(rb'CN=[A-Za-z0-9-]+,CN=[A-Za-z0-9-]+,DC=[A-Za-z0-9-]+(?:,DC=[A-Za-z0-9-]+)+', raw):
                s_val = m.group(0).decode('ascii', errors='replace')
                info.setdefault('cn_naming', []).append(s_val)
            # dsServiceName
            for m in re.finditer(rb'(CN=NTDS Settings,CN=[A-Za-z0-9-$,]+,CN=Servers,[^\x00]{1,150})', raw):
                info.setdefault('dsServiceName', []).append(m.group(1).decode('ascii', errors='replace'))
            # ldapServiceName
            for m in re.finditer(rb'([A-Za-z0-9._-]+:[A-Za-z0-9._-]+@[\x20-\x7e]{1,80})', raw):
                info.setdefault('ldapServiceName', []).append(m.group(1).decode('ascii', errors='replace'))
            # supportedLDAPVersion: 2.9.1 returns INTEGER (3 = LDAPv3)
            # Look for the magic bytes 0x02 0x01 0x03 (INTEGER 3)
            if b'\x02\x01\x03' in raw: info['supports_ldap_v3'] = True
            # supportedSASLMechanisms - GSSAPI / GSS-SPNEGO / NTLM / DIGEST-MD5
            for sasl in [b'GSSAPI', b'GSS-SPNEGO', b'NTLM', b'DIGEST-MD5', b'SIMPLE']:
                if sasl in raw: info.setdefault('sasl', []).append(sasl.decode())
            # Time stamps
            for m in re.finditer(rb'\x18\x0d([\x20-\x7e]{15})', raw):
                info.setdefault('times', []).append(m.group(1).decode('ascii', errors='replace'))
            # Look for SIP/CN/Banner strings 0x04 <len> <utf8>
            for m in re.finditer(rb'\x04([\x01-\x7f])([\x20-\x7e]{4,80})', raw):
                ln2 = m.group(1)[0]
                if ln2 == len(m.group(2)):
                    val = m.group(2).decode('ascii', errors='replace')
                    if any(c in val for c in ['DC=', 'CN=', 'O=']):
                        info.setdefault('octet_strings', []).append(val)
            return info
        except Exception as e:
            return {'err': str(e)[:200]}

    # ============ HTTP probe ============
    def http_probe(host, port, path='/'):
        try:
            s = socket.socket(); s.settimeout(3.0); s.connect((host, port))
            req = f'GET {path} HTTP/1.1\r\nHost: {host}\r\nUser-Agent: probe/1.0\r\nConnection: close\r\n\r\n'.encode()
            s.sendall(req)
            s.settimeout(2.0)
            data = b''
            try:
                while len(data) < 4096:
                    chunk = s.recv(4096)
                    if not chunk: break
                    data += chunk
            except: pass
            s.close()
            if not data: return {'err': 'no data'}
            fl = data.split(b'\r\n', 1)[0].decode('ascii', errors='replace')
            srv = re.search(rb'[Ss]erver:\s*([^\r\n]+)', data)
            auth = re.search(rb'[Ww]ww-[Aa]uthenticate:\s*([^\r\n]+)', data)
            allow = re.search(rb'Allow:\s*([^\r\n]+)', data)
            return {
                'first': fl,
                'server': srv.group(1).strip().decode('ascii', errors='replace') if srv else '',
                'auth': auth.group(1).strip().decode('ascii', errors='replace') if auth else '',
                'allow': allow.group(1).strip().decode('ascii', errors='replace') if allow else '',
                'len': len(data),
            }
        except Exception as e:
            return {'err': str(e)[:80]}

    print('=== Service fingerprinting v5 ===')
    print('Timestamp:', time.strftime('%Y-%m-%dT%H:%M:%S%z'))
    print()

    for h in HOSTS:
        print(f'\n========== {h} ==========')
        print('  SMB:445 (impacket)   ->', impacket_smb_probe(h, 445))
        print('  LDAP:389 (ldap3 raw) ->', ldap3_anonymous(h, 389))
        print('  LDAP:389 (raw BER)   ->', ldap_raw_probe(h, 389))
        print('  KRB:88 (raw v3)      ->', krb_probe_v3(h, 88))
        print('  RDP:3389 (NEG)       ->', rdp_probe(h, 3389))
        print('  HTTP:80              ->', http_probe(h, 80, '/'))
        print('  WinRM:5985 (/wsman)  ->', http_probe(h, 5985, '/wsman'))

    print('\n=== done ===')
    PYEOF
    EVID=/home/djx/yakit-projects/aispace/1942_session_20261212_7afb8/task_1-2_service_fingerprinting/evidence_svc_fingerprint.txt
    python3 /tmp/svc_probe_v5.py > "$EVID" 2>&1
    ls -la "$EVID"
    echo '--- content ---'
    cat "$EVID"
shell: ""
timeout: 90
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 90 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_2482676893.sh
[info] Stdout(stream):
-rw-rw-rw- 1 djx djx 9174 7月   2 11:34 /home/djx/yakit-projects/aispace/1942_session_20261212_7afb8/task_1-2_service_fingerprinting/evidence_svc_fingerprint.txt
--- content ---
=== Service fingerprinting v5 ===
Timestamp: 2026-12-12T11:34:10+0800


========== 192.168.56.10 ==========
  SMB:445 (impacket)   -> {'remote_name': '192.168.56.10', 'remote_host': '192.168.56.10', 'server_name': '', 'server_domain': '', 'dialect': 785, 'isSigningRequired': True, 'challenge': '?', 'null_session': True, 'shares_err': 'SMB SessionError: code: 0xc0000022 - STATUS_ACCESS_DENIED - {Access Denied} A pr'}
  LDAP:389 (ldap3 raw) -> {'anonymous_bind': True, 'defaultNamingContext': 'DC=sevenkingdoms,DC=local', 'rootDomainNamingContext': 'DC=sevenkingdoms,DC=local', 'configurationNamingContext': 'CN=Configuration,DC=sevenkingdoms,DC=local', 'schemaNamingContext': 'CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local', 'forestFunctionality': '7', 'domainFunctionality': '7', 'ldapServiceName': 'sevenkingdoms.local:kingslanding$@SEVENKINGDOMS.LOCAL', 'isGlobalCatalogReady': 'TRUE', 'dsServiceName': 'CN=NTDS Settings,CN=KINGSLANDING,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=sevenkingdoms,DC=local', 'serverName': 'CN=KINGSLANDING,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=sevenkingdoms,DC=local', 'currentTime': '20261212033411.0Z', 'subschemaSubentry': 'CN=Aggregate,CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local', 'isSynchronized': 'TRUE', 'supportedLDAPVersion': ['3', '2'], 'supportedSASLMechanisms': ['GSSAPI', 'GSS-SPNEGO', 'EXTERNAL', 'DIGEST-MD5'], 'supportedLDAPPolicies': ['MaxPoolThreads', 'MaxPercentDirSyncRequests', 'MaxDatagramRecv', 'MaxReceiveBuffer', 'InitRecvTimeout', 'MaxConnections', 'MaxConnIdleTime', 'MaxPageSize', 'MaxBatchReturnMessages', 'MaxQueryDuration', 'MaxDirSyncDuration', 'MaxTempTableSize', 'MaxResultSetSize', 'MinResultSets', 'MaxResultSetsPerConn', 'MaxNotificationPerConn', 'MaxValRange', 'MaxValRangeTransitive', 'ThreadMemoryLimit', 'SystemMemoryLimitPercent'], 'highestCommittedUSN': '100214'}
  LDAP:389 (raw BER)   -> {'len': 49}
  KRB:88 (raw v3)      -> {'err': 'bad length 0'}
  RDP:3389 (NEG)       -> {'err': 'no response', 'raw_hex': ''}
  HTTP:80              -> {'first': 'HTTP/1.1 200 OK', 'server': 'Microsoft-IIS/10.0', 'auth': '', 'allow': '', 'len': 970}
  WinRM:5985 (/wsman)  -> {'first': 'HTTP/1.1 405 ', 'server': 'Microsoft-HTTPAPI/2.0', 'auth': '', 'allow': 'POST', 'len': 136}

========== 192.168.56.11 ==========
  SMB:445 (impacket)   -> {'remote_name': '192.168.56.11', 'remote_host': '192.168.56.11', 'server_name': '', 'server_domain': '', 'dialect': 785, 'isSigningRequired': True, 'challenge': '?', 'null_session': True, 'shares_err': 'SMB SessionError: code: 0xc0000022 - STATUS_ACCESS_DENIED - {Access Denied} A pr'}
  LDAP:389 (ldap3 raw) -> {'anonymous_bind': True, 'defaultNamingContext': 'DC=north,DC=sevenkingdoms,DC=local', 'rootDomainNamingContext': 'DC=sevenkingdoms,DC=local', 'configurationNamingContext': 'CN=Configuration,DC=sevenkingdoms,DC=local', 'schemaNamingContext': 'CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local', 'forestFunctionality': '7', 'domainFunctionality': '7', 'ldapServiceName': 'sevenkingdoms.local:winterfell$@NORTH.SEVENKINGDOMS.LOCAL', 'isGlobalCatalogReady': 'TRUE', 'dsServiceName': 'CN=NTDS Settings,CN=WINTERFELL,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=sevenkingdoms,DC=local', 'serverName': 'CN=WINTERFELL,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=sevenkingdoms,DC=local', 'currentTime': '20261212033411.0Z', 'subschemaSubentry': 'CN=Aggregate,CN=Schema,CN=Configuration,DC=sevenkingdoms,DC=local', 'isSynchronized': 'TRUE', 'supportedLDAPVersion': ['3', '2'], 'supportedSASLMechanisms': ['GSSAPI', 'GSS-SPNEGO', 'EXTERNAL', 'DIGEST-MD5'], 'supportedLDAPPolicies': ['MaxPoolThreads', 'MaxPercentDirSyncRequests', 'MaxDatagramRecv', 'MaxReceiveBuffer', 'InitRecvTimeout', 'MaxConnections', 'MaxConnIdleTime', 'MaxPageSize', 'MaxBatchReturnMessages', 'MaxQueryDuration', 'MaxDirSyncDuration', 'MaxTempTableSize', 'MaxResultSetSize', 'MinResultSets', 'MaxResultSetsPerConn', 'MaxNotificationPerConn', 'MaxValRange', 'MaxValRangeTransitive', 'ThreadMemoryLimit', 'SystemMemoryLimitPercent'], 'highestCommittedUSN': '52068'}
  LDAP:389 (raw BER)   -> {'len': 49}
  KRB:88 (raw v3)      -> {'err': 'bad length 0'}
  RDP:3389 (NEG)       -> {'err': 'no response', 'raw_hex': ''}
  HTTP:80              -> {'err': '[Errno 111] Connection refused'}
  WinRM:5985 (/wsman)  -> {'first': 'HTTP/1.1 405 ', 'server': 'Microsoft-HTTPAPI/2.0', 'auth': '', 'allow': 'POST', 'len': 136}

========== 192.168.56.12 ==========
  SMB:445 (impacket)   -> {'remote_name': '192.168.56.12', 'remote_host': '192.168.56.12', 'server_name': '', 'server_domain': '', 'dialect': 785, 'isSigningRequired': True, 'challenge': '?', 'null_session': True, 'shares_err': 'SMB SessionError: code: 0xc0000022 - STATUS_ACCESS_DENIED - {Access Denied} A pr'}
  LDAP:389 (ldap3 raw) -> {'anonymous_bind': True, 'defaultNamingContext': 'DC=essos,DC=local', 'rootDomainNamingContext': 'DC=essos,DC=local', 'configurationNamingContext': 'CN=Configuration,DC=essos,DC=local', 'schemaNamingContext': 'CN=Schema,CN=Configuration,DC=essos,DC=local', 'forestFunctionality': '7', 'domainFunctionality': '7', 'ldapServiceName': 'essos.local:meereen$@ESSOS.LOCAL', 'isGlobalCatalogReady': 'TRUE', 'dsServiceName': 'CN=NTDS Settings,CN=MEEREEN,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=essos,DC=local', 'serverName': 'CN=MEEREEN,CN=Servers,CN=Default-First-Site-Name,CN=Sites,CN=Configuration,DC=essos,DC=local', 'currentTime': '20261212033411.0Z', 'subschemaSubentry': 'CN=Aggregate,CN=Schema,CN=Configuration,DC=essos,DC=local', 'isSynchronized': 'TRUE', 'supportedLDAPVersion': ['3', '2'], 'supportedSASLMechanisms': ['GSSAPI', 'GSS-SPNEGO', 'EXTERNAL', 'DIGEST-MD5'], 'supportedLDAPPolicies': ['MaxPoolThreads', 'MaxPercentDirSyncRequests', 'MaxDatagramRecv', 'MaxReceiveBuffer', 'InitRecvTimeout', 'MaxConnections', 'MaxConnIdleTime', 'MaxPageSize', 'MaxBatchReturnMessages', 'MaxQueryDuration', 'MaxDirSyncDuration', 'MaxTempTableSize', 'MaxResultSetSize', 'MinResultSets', 'MaxResultSetsPerConn', 'MaxNotificationPerConn', 'MaxValRange', 'MaxValRangeTransitive', 'ThreadMemoryLimit', 'SystemMemoryLimitPercent'], 'highestCommittedUSN': '26856'}
  LDAP:389 (raw BER)   -> {'len': 49}
  KRB:88 (raw v3)      -> {'err': 'bad length 0'}
  RDP:3389 (NEG)       -> {'err': 'no response', 'raw_hex': ''}
  HTTP:80              -> {'err': '[Errno 111] Connection refused'}
  WinRM:5985 (/wsman)  -> {'first': 'HTTP/1.1 405 ', 'server': 'Microsoft-HTTPAPI/2.0', 'auth': '', 'allow': 'POST', 'len': 136}

========== 192.168.56.22 ==========
  SMB:445 (impacket)   -> {'remote_name': '192.168.56.22', 'remote_host': '192.168.56.22', 'server_name': '', 'server_domain': '', 'dialect': 785, 'isSigningRequired': True, 'challenge': '?', 'null_session': False, 'null_session_err': 'SMB SessionError: code: 0xc0000022 - STATUS_ACCESS_DENIED - {Access Denied} A process has requested access to an object '}
  LDAP:389 (ldap3 raw) -> {'err': 'socket connection error while opening: [Errno 111] Connection refused', 'tb': '  BaseStrategy.open(self, reset_usage, read_server_info)\n  File "/home/djx/.local/lib/python3.8/site-packages/ldap3/strategy/base.py", line 146, in open\n    raise exception_history[0][0]\nldap3.core.exceptions.LDAPSocketOpenError: socket connection error while opening: [Errno 111] Connection refused\n'}
  LDAP:389 (raw BER)   -> {'err': '[Errno 111] Connection refused'}
  KRB:88 (raw v3)      -> {'err': '[Errno 111] Connection refused'}
  RDP:3389 (NEG)       -> {'err': 'no response', 'raw_hex': ''}
  HTTP:80              -> {'first': 'HTTP/1.1 200 OK', 'server': 'Microsoft-IIS/10.0', 'auth': '', 'allow': '', 'len': 415}
  WinRM:5985 (/wsman)  -> {'first': 'HTTP/1.1 405 ', 'server': 'Microsoft-HTTPAPI/2.0', 'auth': '', 'allow': 'POST', 'len': 136}

========== 192.168.56.23 ==========
  SMB:445 (impacket)   -> {'remote_name': '192.168.56.23', 'remote_host': '192.168.56.
[info] Execution completed in 0s
``````````

## STDERR

(empty)
