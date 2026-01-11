class Game
  def initialize
    puts "Novo objeto de jogo foi criado"

    @name = "Pes"
    @genre = "Esporte"
    @multiplayer = true
    @versions = [2018, 2019, 2020]
    @price = 100
  end

  def information
    puts "O jogo é do gênero #{@genre} e as versões: #{@versions}"
  end

  def techinical_sheet
    puts "##Dados do Jogo##"
    puts "Nome do jogo: #{@name}"
    puts "Gênero do jogo #{@price}"
  end

  def to_s
    "#{@genre}-#{@multiplayer}-#{@versions}"
  end
end



game = Game.new 

puts game.information
puts game.techinical_sheet
puts game 