# Master slave configuration
## Master side

### Modify pg_hba.conf

```
listen_addresses = '*'
archive_mode = on
archive_command = '/bin/date'
wal_level = replica
max_wal_senders = 32
wal_keep_segments = 64
wal_sender_timeout = 60s
```

### Create replica role

```
CREATE ROLE replica login replication encrypted password '1Wu5GmW4#XMuQUnhdV3M';
```

## Slave side

Remove all Existing Data
```
rm -rf /var/lib/postgresql/data/*
```

Configure Base Backup

```
/opt/bitnami/postgresql/bin/pg_basebackup -h 100.99.156.118 -D /var/lib/postgresql/data -U postgres -v -P --wal-method=stream

```

Modify `postgresql.cong`

```
echo "primary_conninfo = 'host=100.99.156.118 port=5432 user=postgres password=9h#n9XwPEqf!TC3TAYfJ'" >> /var/lib/postgresql/data/postgresql.conf
```

Create Standby Signal File
```
touch /var/lib/postgresql/data/standby.signal
```