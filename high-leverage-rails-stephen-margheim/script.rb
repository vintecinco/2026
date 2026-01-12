# frozen_string_literal: true


require "active_record"
require "logger"

ActiveRecord::Base.establish_connection(adapter: "sqlite3", database: ":memory:")
ActiveRecord::Base.logger = Logger.new(STDOUT, formatter: proc{|*, msg| "#{msg}\n" })

ActiveRecord::Schema.define do
  create_table :posts do |t|
    t.timestamps
    t.binary :binary
    t.boolean :boolean
    t.text :text
    t.integer :integer
    t.float :float
    t.decimal :decimal
    t.date :date
    t.time :time
    t.datetime :datetime

    t.json :json
  end

  class Post < ActiveRecord::Base

  end
end

