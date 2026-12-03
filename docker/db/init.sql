-- テストは DATABASE_URL の DB 名に _test_N を付けた DB を自動作成するため、その範囲だけ作成・操作を許可する
GRANT ALL PRIVILEGES ON `laravel\_test\_%`.* TO 'laravel'@'%';
