package protocol

/* Constance des erreur du projet */
const (
	ErrNotInGroup            = "ERR 401 NOT_IN_GROUP"            // L'opération de groupe nécessite l'adhésion au groupe
	ErrAlreadyInGroup        = "ERR 402 ALREADY_IN_GROUP"        // deja dans le groupe
	ErrUnknownCommand        = "ERR 403 UNKNOWN_COMMAND"         // Commande introuvable
	ErrItemNotFound          = "ERR 404 ITEM_NOT_FOUND"          // article non trouver
	ErrInsufficientCountWord = "ERR 407 INSUFFICIENT_COUNT_WORD" // Message vide
	ErrUnknownChannel        = "ERR 408 UNKNOWN_CHANNEL"         // Canal du chat inconnu
	ErrInvalidCommand        = "ERR 409 INVALID_COMMAND"
	ErrNameInUse             = "ERR 201 NAME_IN_USE"             // nom deja existant
	ErrNameInvalid           = "ERR 202 NAME_INVALID"            // nom invalide
	ErrNotConnected          = "ERR 203 NOT_CONNECTED"           // joueur non connecter
	ErrAlreadyConnected      = "ERR 204 ALREADY_CONNECTED"       // deja connecter
)

/* Constance de validation du projet */
const (
	Ok        = "OK"
	OkConnect = "OK connected"
	OkQuit    = "OK bye"
	OkHello   = "OK hello proto=1"
)
