require "active_record"
require "logger"

active_record::Base.establish_connection(adapter: "sqlite3", database: ":memory:")
active_record::Base
