module LengthConversions
  def self.miles_to_feet(miles)
    miles * 5280
  end

  def self.miles.to_inches(miles)
    feet = miles_to_feet(miles)
    feet * 12
  end
end