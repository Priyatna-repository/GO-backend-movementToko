sudo -u postgres psql -c "CREATE ROLE toko_app LOGIN PASSWORD 'toko_app_pass';"
sudo -u postgres psql -c "CREATE DATABASE toko_backend OWNER toko_app;"
