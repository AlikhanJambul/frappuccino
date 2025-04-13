✅ 2. Access pgAdmin
After running:

bash
Copy
Edit
docker-compose up --build
Go to:
http://localhost:5050

Log in with:

Email: admin@pg.com

Password: admin

✅ 3. Connect to PostgreSQL from pgAdmin
Inside pgAdmin:

Go to "Add New Server"

In the dialog:

General tab

Name: Postgres

Connection tab

Host: db (this matches the Docker Compose service name)

Port: 5432

Username: latte

Password: latte

Click Save, and you're connected! 🎉