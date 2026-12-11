load("@ytt:data", "data")

# The Carvel package's name.
def ref():
  return "vks-terminal." + data.values.domain
end
