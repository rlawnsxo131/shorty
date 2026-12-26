### docker compose 실행및 종료
``` bash
$ docker compose -f ./__docker__/docker-compose.yaml up -d
$ docker compose -f ./__docker__/docker-compose.yaml down
```

### 컨테이너 내부 접근시
```bash
# mysql
$ docker exec -it shorty-mysql mysql -u shorty_user -pshorty_secret_password! shorty
$ docker exec -it shorty-mysql mysql -u root -proot_secret_password!

# valkey
$ docker exec -it shorty-valkey-cache valkey-cli -a valkey_secret_password!
$ docker exec -it shorty-valkey-state valkey-cli -a valkey_state_secret_password!
```

### 컨테이너 내부 접근시(호스트에 mysql 이나 valkey-cli 설치시)
```bash
# mysql
mysql -h 127.0.0.1 -P 3306 -u shorty_user -pshorty_secret_password! shorty

# valkey cache
valkey-cli -h 127.0.0.1 -p 6379 -a valkey_secret_password!

# valkey state
valkey-cli -h 127.0.0.1 -p 6380 -a valkey_state_secret_password!
```