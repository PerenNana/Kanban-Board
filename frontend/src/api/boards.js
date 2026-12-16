import { client } from "./client";

export const getBoards = () => client.get('/boards').then((r) => r.data)
export const getBoard = (id) => client.get(`/board/${id}`).then((r) => data)
export const createBoard = (name) => client.post('/board/', { name }).then((r) => r.data)
export const updateBoard = (id, name) => client.put('/board/', { id, name }).then((r) => r.data)
export const deleteBoard = (id) => client.delete('/board/', { data: { id } })