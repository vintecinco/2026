require 'pg'

conn = PG.connect(
  dbname: 'app_db',
  user: 'postgres',
  password: 'app_password',
  host: 'localhost',
  port: 5432
)


query = 'SELECT * FROM jogo'


begin
  result = conn.exec(query)
  result.each do |row|
    puts "ID: #{row['id']} - Nome: #{row['name']} - Ano: #{row['year']} - Score "
  end
ensure
  conn.close if conn
end