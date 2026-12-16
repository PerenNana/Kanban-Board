import { client } from "./client";

export const getColumns = (boardId) => client.get(`/column/${boardId}`).then((r) => r.data)
export const createColumn = (name) => client.post('/column/', { name }).then((r) => r.data)
export const updateColumn = (id, name) => client.put('/column/', { id, name }).then((r) => r.data)
export const deleteColumn = (id) => client.delete('/column/', { data: { id } })