import { Module } from '@nestjs/common';
import { AuthController } from './auth.controller';
import { AuthService } from './auth.service';
import { PrismaModule } from 'src/prisma/prisma.module';
import { ConfigModule } from '@nestjs/config';
import { NodemailerModule } from 'src/nodemailer/nodemailer.module';
import { JwtModule } from '@nestjs/jwt';
import { GoogleStrategy } from './strategies/google-auth.strategy';

@Module({
  imports: [PrismaModule, ConfigModule, NodemailerModule, JwtModule],
  controllers: [AuthController],
  providers: [AuthService, GoogleStrategy],
})
export class AuthModule {}
