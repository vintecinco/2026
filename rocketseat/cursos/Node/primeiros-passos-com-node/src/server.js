import http from 'node:http'
import { Database } from './database.js'
import { json } from './middlewares/json.js'


const users = []


const server = http.createServer(async (req, res) => {
    const { method, url } = req

    await json(req,res)

    if (method === 'GET' && url === '/users') {
        
        const users = Database.select('users')

        return res.end(JSON.stringify(users))
    }

    if (method === 'POST' && url === '/users'){

        const { name, email } = req.body

        const user = {
            id: 1,
            name,
            email,
        }

        Database.insert('users', user)

        return res.writeHead(201).end()
    }

    return res.writeHead(404).end()
})


console.log("Servidor aberto na porta 3333")
server.listen(3333)
