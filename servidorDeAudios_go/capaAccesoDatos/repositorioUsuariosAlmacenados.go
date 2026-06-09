package capaaccesodatos

type Usuario struct {
	Nickname   string
	Contrasena string
}

type RepositorioUsuarios struct {
	usuarios []Usuario
}

var instanciaUsuarios *RepositorioUsuarios

func GetRepositorioUsuarios() *RepositorioUsuarios {
	if instanciaUsuarios == nil {
		instanciaUsuarios = &RepositorioUsuarios{
			usuarios: []Usuario{
				{"Juliana", "1234"},
				{"Carlos", "abcd"},
				{"Ana", "pass"},
				{"Aleja", "1234"},
			},
		}
	}
	return instanciaUsuarios
}

func (r *RepositorioUsuarios) ValidarCredenciales(nick, pass string) bool {
	for _, u := range r.usuarios {
		if u.Nickname == nick && u.Contrasena == pass {
			return true
		}
	}
	return false
}
