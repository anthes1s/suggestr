FROM node:22-alpine

WORKDIR /app

COPY package*.json ./
RUN npm install

COPY prisma/schema.prisma ./prisma/schema.prisma
RUN npx prisma generate

COPY . .

CMD [ "npm", "run", "start" ]