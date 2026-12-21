package chat

import "github.com/lib/pq"

func (r *ChatRepo) GetExistingChatUsers(userID int, ids []int) ([]int, error) {
	query := `
	SELECT DISTINCT (m->>'id')::int AS user_id
	FROM chats c
	JOIN jsonb_array_elements(c.members) m ON TRUE
	WHERE c.type = 'private'
	AND c.members @> jsonb_build_array(jsonb_build_object('id', $1::int))
	AND (m->>'id')::int = ANY($2::int[])
	AND (m->>'id')::int != $1;
	`

	rows, err := r.db.Query(query, userID, pq.Array(ids))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]int, 0)

	for rows.Next() {
		var id int
		rows.Scan(&id)
		result = append(result, id)
	}

	return result, nil
}
